package provider

import (
	"encoding/json"
	"fmt"
	"github.com/matsuzj/terraform-provider-backlog/internal/client"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func testFactories(httpClient *http.Client) map[string]func() (tfprotov6.ProviderServer, error) {
	return map[string]func() (tfprotov6.ProviderServer, error){"backlog": providerserver.NewProtocol6WithError(&backlogProvider{version: "test", clientOptions: []client.Option{client.WithHTTPClient(httpClient)}})}
}

type projectAPIFixture struct {
	mu      sync.Mutex
	project map[string]any
	deleted bool
}

func newProjectAPIFixture() *projectAPIFixture {
	return &projectAPIFixture{project: map[string]any{
		"id": int64(123), "projectKey": "EXAMPLE", "name": "Example Project",
		"chartEnabled": false, "useResolvedForChart": false, "subtaskingEnabled": false,
		"grandchildIssueEnabled": false, "projectLeaderCanEditProjectLeader": false,
		"useWiki": true, "useDocument": true, "useFileSharing": true, "useWikiTreeView": true,
		"useSubversion": false, "useGit": true, "useOriginalImageSizeAtWiki": false,
		"textFormattingRule": "markdown", "archived": false, "displayOrder": int64(100), "useDevAttributes": true,
	}}
}

func (f *projectAPIFixture) handler(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	if r.Header.Get("Backlog-API-Key") != "test-key" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	validPath := r.URL.Path == "/api/v2/projects" || r.URL.Path == "/api/v2/projects/123" || r.URL.Path == "/api/v2/projects/EXAMPLE" || r.URL.Path == "/api/v2/projects/UPDATED"
	if !validPath {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	switch r.Method {
	case http.MethodPost:
		_ = r.ParseForm()
		f.deleted = false
		f.project["projectKey"] = r.Form.Get("key")
		f.project["name"] = r.Form.Get("name")
		w.WriteHeader(http.StatusCreated)
	case http.MethodPatch:
		_ = r.ParseForm()
		if value := r.Form.Get("key"); value != "" {
			f.project["projectKey"] = value
		}
		if value := r.Form.Get("name"); value != "" {
			f.project["name"] = value
		}
	case http.MethodDelete:
		if f.deleted {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"errors":[{"message":"No project.","code":6}]}`))
			return
		}
		f.deleted = true
	case http.MethodGet:
		if f.deleted {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"errors":[{"message":"No project.","code":6}]}`))
			return
		}
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	_ = json.NewEncoder(w).Encode(f.project)
}

func TestUnitProjectResourceLifecycleAndImport(t *testing.T) {
	fixture := newProjectAPIFixture()
	server := httptest.NewTLSServer(http.HandlerFunc(fixture.handler))
	defer server.Close()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testFactories(server.Client()),
		Steps: []resource.TestStep{
			{
				Config: projectResourceConfig(server.URL, "EXAMPLE", "Example Project"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("backlog_project.test", "id", "123"),
					resource.TestCheckResourceAttr("backlog_project.test", "project_key", "EXAMPLE"),
					resource.TestCheckResourceAttr("backlog_project.test", "text_formatting_rule", "markdown"),
				),
			},
			{
				Config: projectResourceConfig(server.URL, "UPDATED", "Updated Project"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("backlog_project.test", "id", "123"),
					resource.TestCheckResourceAttr("backlog_project.test", "project_key", "UPDATED"),
					resource.TestCheckResourceAttr("backlog_project.test", "name", "Updated Project"),
				),
			},
			{
				ResourceName:      "backlog_project.test",
				ImportState:       true,
				ImportStateId:     "123",
				ImportStateVerify: true,
			},
		},
	})
}

func TestUnitProjectResourceCreateArchiveFailure(t *testing.T) {
	fixture := newProjectAPIFixture()
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPatch && r.URL.Path == "/api/v2/projects/123" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"errors":[{"message":"Archive failed.","code":7}]}`))
			return
		}
		fixture.handler(w, r)
	}))
	defer server.Close()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testFactories(server.Client()),
		Steps: []resource.TestStep{
			{
				Config: providerConfig(server.URL) + `
resource "backlog_project" "test" {
  project_key = "EXAMPLE"
  name        = "Example Project"
  archived    = true
}
`,
				ExpectError: regexp.MustCompile(`(?s)ID[\s│]+123\..*?terraform[\s│]+untaint[\s│]+<resource[\s│]+address>[\s│]+and[\s│]+then[\s│]+terraform[\s│]+apply`),
			},
			{
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("backlog_project.test", "id", "123"),
					resource.TestCheckResourceAttr("backlog_project.test", "archived", "false"),
				),
			},
		},
	})
}

func TestUnitProjectResourceRemovesMissingState(t *testing.T) {
	fixture := newProjectAPIFixture()
	server := httptest.NewTLSServer(http.HandlerFunc(fixture.handler))
	defer server.Close()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testFactories(server.Client()),
		Steps: []resource.TestStep{
			{Config: projectResourceConfig(server.URL, "EXAMPLE", "Example Project")},
			{
				PreConfig: func() {
					fixture.mu.Lock()
					fixture.deleted = true
					fixture.mu.Unlock()
				},
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
			},
			{
				Config:             projectResourceConfig(server.URL, "EXAMPLE", "Example Project"),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestUnitProjectDataSourceByKeyAndID(t *testing.T) {
	for _, selector := range []string{`project_key = "EXAMPLE"`, `id = 123`} {
		selector := selector
		t.Run(strings.ReplaceAll(selector, " ", "_"), func(t *testing.T) {
			fixture := newProjectAPIFixture()
			server := httptest.NewTLSServer(http.HandlerFunc(fixture.handler))
			defer server.Close()
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: testFactories(server.Client()),
				Steps: []resource.TestStep{{
					Config: providerConfig(server.URL) + "\ndata \"backlog_project\" \"test\" {\n  " + selector + "\n}\n",
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("data.backlog_project.test", "id", "123"),
						resource.TestCheckResourceAttr("data.backlog_project.test", "project_key", "EXAMPLE"),
					),
				}},
			})
		})
	}
}

func TestProviderEnvironmentFallback(t *testing.T) {
	t.Setenv("BACKLOG_BASE_URL", "https://example.backlog.com")
	t.Setenv("BACKLOG_API_KEY", "environment-key")
	if got := valueOrEnv(types.StringNull(), "BACKLOG_BASE_URL"); got != "https://example.backlog.com" {
		t.Fatalf("base URL = %q", got)
	}
	if got := valueOrEnv(types.StringValue("configured"), "BACKLOG_API_KEY"); got != "configured" {
		t.Fatalf("API key = %q", got)
	}
}

func providerConfig(baseURL string) string {
	return fmt.Sprintf(`provider "backlog" {
  base_url = %s
  api_key  = "test-key"
}
`, strconv.Quote(baseURL))
}

func projectResourceConfig(baseURL, key, name string) string {
	return providerConfig(baseURL) + fmt.Sprintf(`
resource "backlog_project" "test" {
  project_key = %s
  name        = %s
}
`, strconv.Quote(key), strconv.Quote(name))
}
