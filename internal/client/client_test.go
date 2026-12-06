package client

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

const projectJSON = `{
  "id": 123,
  "projectKey": "EXAMPLE",
  "name": "Example Project",
  "chartEnabled": false,
  "useResolvedForChart": false,
  "subtaskingEnabled": true,
  "grandchildIssueEnabled": false,
  "projectLeaderCanEditProjectLeader": false,
  "useWiki": true,
  "useDocument": true,
  "useFileSharing": true,
  "useWikiTreeView": true,
  "useSubversion": false,
  "useGit": true,
  "useOriginalImageSizeAtWiki": false,
  "textFormattingRule": "markdown",
  "archived": false,
  "displayOrder": 100,
  "useDevAttributes": true
}`

func TestProjectCRUDAndAuthentication(t *testing.T) {
	t.Parallel()
	var requests int
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if got := r.Header.Get("Backlog-API-Key"); got != "top-secret" {
			t.Errorf("Backlog-API-Key = %q, want top-secret", got)
		}
		if strings.Contains(r.URL.String(), "top-secret") {
			t.Error("API key leaked into request URL")
		}
		w.Header().Set("Content-Type", "application/json")
		switch requests {
		case 1:
			assertRequest(t, r, http.MethodPost, "/api/v2/projects")
			assertForm(t, r, url.Values{"key": {"EXAMPLE"}, "name": {"Example Project"}, "subtaskingEnabled": {"true"}})
			w.WriteHeader(http.StatusCreated)
		case 2:
			assertRequest(t, r, http.MethodGet, "/api/v2/projects/123")
		case 3:
			assertRequest(t, r, http.MethodPatch, "/api/v2/projects/123")
			assertForm(t, r, url.Values{"key": {"RENAMED"}, "name": {"Renamed Project"}})
		case 4:
			assertRequest(t, r, http.MethodDelete, "/api/v2/projects/123")
		}
		_, _ = io.WriteString(w, projectJSON)
	}))
	defer server.Close()

	c, err := New(server.URL, "top-secret", WithHTTPClient(server.Client()), WithMaxRetries(0))
	if err != nil {
		t.Fatal(err)
	}
	enabled := true
	project, err := c.CreateProject(context.Background(), ProjectInput{ProjectKey: "EXAMPLE", Name: "Example Project", SubtaskingEnabled: &enabled})
	if err != nil {
		t.Fatal(err)
	}
	if project.ID != 123 {
		t.Fatalf("ID = %d, want 123", project.ID)
	}
	if _, err = c.GetProject(context.Background(), "123"); err != nil {
		t.Fatal(err)
	}
	if _, err = c.UpdateProject(context.Background(), 123, ProjectInput{ProjectKey: "RENAMED", Name: "Renamed Project"}); err != nil {
		t.Fatal(err)
	}
	if err = c.DeleteProject(context.Background(), 123); err != nil {
		t.Fatal(err)
	}
}

func TestAPIErrorMappingsAndRedaction(t *testing.T) {
	t.Parallel()
	statuses := []struct {
		status int
		target error
	}{
		{http.StatusUnauthorized, ErrUnauthorized}, {http.StatusForbidden, ErrForbidden},
		{http.StatusNotFound, ErrNotFound}, {http.StatusTooManyRequests, ErrRateLimited},
		{http.StatusInternalServerError, ErrServer},
	}
	for _, test := range statuses {
		t.Run(http.StatusText(test.status), func(t *testing.T) {
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(test.status)
				_, _ = io.WriteString(w, `{"errors":[{"message":"request failed","code":6,"moreInfo":""}]}`)
			}))
			defer server.Close()
			c, err := New(server.URL, "never-print-this", WithHTTPClient(server.Client()), WithMaxRetries(0))
			if err != nil {
				t.Fatal(err)
			}
			_, err = c.GetProject(context.Background(), "123")
			if !errors.Is(err, test.target) {
				t.Fatalf("error = %v, want errors.Is(%v)", err, test.target)
			}
			if strings.Contains(err.Error(), "never-print-this") {
				t.Fatal("API key leaked into error")
			}
		})
	}
}

func TestGetRetriesServerError(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = io.WriteString(w, projectJSON)
	}))
	defer server.Close()
	c, err := New(server.URL, "secret", WithHTTPClient(server.Client()), WithMaxRetries(1))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.GetProject(context.Background(), "123"); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 {
		t.Fatalf("calls = %d, want 2", calls.Load())
	}
}

func TestUserAgentHeader(t *testing.T) {
	t.Parallel()
	const userAgent = "terraform-provider-backlog/1.2.3"
	var mu sync.Mutex
	var got []string
	var getCalls int
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		got = append(got, r.Method+" "+r.Header.Get("User-Agent"))
		if r.Method == http.MethodGet {
			getCalls++
			if getCalls == 1 {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
		}
		_, _ = io.WriteString(w, projectJSON)
	}))
	defer server.Close()
	c, err := New(server.URL, "top-secret", WithHTTPClient(server.Client()), WithMaxRetries(1), WithUserAgent(userAgent))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := c.CreateProject(ctx, ProjectInput{ProjectKey: "EXAMPLE", Name: "Example Project"}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.GetProject(ctx, "123"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.UpdateProject(ctx, 123, ProjectInput{ProjectKey: "RENAMED", Name: "Renamed Project"}); err != nil {
		t.Fatal(err)
	}
	if err := c.DeleteProject(ctx, 123); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	want := []string{
		"POST " + userAgent,
		"GET " + userAgent,
		"GET " + userAgent,
		"PATCH " + userAgent,
		"DELETE " + userAgent,
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("requests = %q, want %q", got, want)
	}
	for _, request := range got {
		if strings.Contains(request, "top-secret") {
			t.Fatal("API key leaked into User-Agent")
		}
	}
}

func TestUserAgentDefaultsToGoClient(t *testing.T) {
	t.Parallel()
	var got atomic.Value
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got.Store(r.Header.Get("User-Agent"))
		_, _ = io.WriteString(w, projectJSON)
	}))
	defer server.Close()
	c, err := New(server.URL, "secret", WithHTTPClient(server.Client()), WithMaxRetries(0))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.GetProject(context.Background(), "123"); err != nil {
		t.Fatal(err)
	}
	userAgent, _ := got.Load().(string)
	if userAgent == "" || strings.HasPrefix(userAgent, "terraform-provider-backlog") {
		t.Fatalf("User-Agent = %q, want Go's default", userAgent)
	}
}

func TestMutationIsNotRetried(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()
	c, err := New(server.URL, "secret", WithHTTPClient(server.Client()), WithMaxRetries(3))
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.CreateProject(context.Background(), ProjectInput{ProjectKey: "TEST", Name: "Test"})
	if !errors.Is(err, ErrServer) {
		t.Fatalf("error = %v, want server error", err)
	}
	if calls.Load() != 1 {
		t.Fatalf("calls = %d, want 1", calls.Load())
	}
}

func TestRedirectDoesNotForwardAPIKey(t *testing.T) {
	target := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Error("redirect target received a request") }))
	defer target.Close()
	origin := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusTemporaryRedirect)
	}))
	defer origin.Close()
	c, err := New(origin.URL, "secret", WithHTTPClient(origin.Client()))
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.GetProject(context.Background(), "1")
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 307 {
		t.Fatalf("expected redirect diagnostic, got %v", err)
	}
}
func TestNewRejectsUnsafeBaseURLsAndEmptyCredentials(t *testing.T) {
	t.Parallel()
	for _, baseURL := range []string{
		"example.backlog.com",
		"http://example.backlog.com",
		"https://user:password@example.backlog.com",
		"https://example.backlog.com/api/v2",
		"https://example.backlog.com?apiKey=secret",
	} {
		if _, err := New(baseURL, "secret"); err == nil {
			t.Errorf("New(%q) succeeded, want error", baseURL)
		}
	}
	if _, err := New("https://example.backlog.com", "  "); err == nil {
		t.Error("New accepted a blank API key")
	}
}

func assertRequest(t *testing.T, request *http.Request, method, path string) {
	t.Helper()
	if request.Method != method || request.URL.Path != path {
		t.Errorf("request = %s %s, want %s %s", request.Method, request.URL.Path, method, path)
	}
}

func assertForm(t *testing.T, request *http.Request, want url.Values) {
	t.Helper()
	if err := request.ParseForm(); err != nil {
		t.Fatal(err)
	}
	for key, values := range want {
		if got := request.Form[key]; strings.Join(got, ",") != strings.Join(values, ",") {
			t.Errorf("form[%s] = %v, want %v", key, got, values)
		}
	}
}
