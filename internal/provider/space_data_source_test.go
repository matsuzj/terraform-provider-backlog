package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestUsersDataSource(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/api/v2/users" || r.URL.RawQuery != "" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
		}
		json.NewEncoder(w).Encode([]map[string]any{
			{"id": 42, "userId": "alice", "name": "Alice", "roleType": 1, "lang": "ja", "mailAddress": "alice@example.invalid", "nulabAccount": map[string]any{"nulabId": "x"}, "lastLoginTime": "2026-01-01T00:00:00Z"},
			{"id": 43, "userId": "bob", "name": "Bob", "roleType": 2, "mailAddress": "bob@example.invalid"},
		})
	}))
	defer server.Close()
	const address = "data.backlog_users.all"
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: testFactories(server.Client()), Steps: []resource.TestStep{
		{Config: providerConfig(server.URL) + `data "backlog_users" "all" {}`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr(address, "items.#", "2"),
				resource.TestCheckResourceAttr(address, "items.0.id", "42"),
				resource.TestCheckResourceAttr(address, "items.0.user_id", "alice"),
				resource.TestCheckResourceAttr(address, "items.0.name", "Alice"),
				resource.TestCheckResourceAttr(address, "items.1.user_id", "bob"),
				resource.TestCheckNoResourceAttr(address, "items.0.mail_address"),
				resource.TestCheckNoResourceAttr(address, "items.0.mailAddress"),
			)},
	}})
}

func TestTeamsDataSourcePaginates(t *testing.T) {
	const total = 101
	var mu sync.Mutex
	offsets := map[string]bool{}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		query := r.URL.Query()
		if r.Method != "GET" || r.URL.Path != "/api/v2/teams" || query.Get("count") != "100" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
		}
		offset, err := strconv.Atoi(query.Get("offset"))
		if err != nil {
			t.Errorf("missing offset in %s", r.URL)
		}
		offsets[query.Get("offset")] = true
		page := []map[string]any{}
		for i := offset; i < min(offset+100, total); i++ {
			page = append(page, map[string]any{"id": i + 1, "name": fmt.Sprintf("team-%d", i+1), "members": []map[string]any{{"id": 1, "mailAddress": "a@example.invalid"}}})
		}
		json.NewEncoder(w).Encode(page)
	}))
	defer server.Close()
	const address = "data.backlog_teams.all"
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: testFactories(server.Client()), Steps: []resource.TestStep{
		{Config: providerConfig(server.URL) + `data "backlog_teams" "all" {}`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr(address, "items.#", "101"),
				resource.TestCheckResourceAttr(address, "items.0.id", "1"),
				resource.TestCheckResourceAttr(address, "items.0.name", "team-1"),
				resource.TestCheckResourceAttr(address, "items.100.id", "101"),
				resource.TestCheckResourceAttr(address, "items.100.name", "team-101"),
				resource.TestCheckNoResourceAttr(address, "items.0.members.#"),
			)},
	}})
	if !offsets["0"] || !offsets["100"] || len(offsets) != 2 {
		t.Errorf("requested offsets %v, want 0 and 100", offsets)
	}
}

func teamPage(from, to int) []map[string]any {
	page := []map[string]any{}
	for i := from; i < to; i++ {
		page = append(page, map[string]any{"id": i + 1, "name": fmt.Sprintf("team-%d", i+1)})
	}
	return page
}

func TestTeamsDataSourceExactlyOneFullPage(t *testing.T) {
	var mu sync.Mutex
	offsets := map[string]bool{}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		query := r.URL.Query()
		if query.Get("count") != "100" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
		}
		offset, _ := strconv.Atoi(query.Get("offset"))
		offsets[query.Get("offset")] = true
		json.NewEncoder(w).Encode(teamPage(offset, min(offset+100, 100)))
	}))
	defer server.Close()
	const address = "data.backlog_teams.all"
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: testFactories(server.Client()), Steps: []resource.TestStep{
		{Config: providerConfig(server.URL) + `data "backlog_teams" "all" {}`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr(address, "items.#", "100"),
				resource.TestCheckResourceAttr(address, "items.99.id", "100"),
			)},
	}})
	if !offsets["0"] || !offsets["100"] || len(offsets) != 2 {
		t.Errorf("requested offsets %v, want 0 and 100", offsets)
	}
}

func TestTeamsDataSourceOffsetIgnored(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(teamPage(0, 100))
	}))
	defer server.Close()
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: testFactories(server.Client()), Steps: []resource.TestStep{
		{Config: providerConfig(server.URL) + `data "backlog_teams" "all" {}`,
			ExpectError: regexp.MustCompile(`(?s)Could not list teams.*team pagination is not advancing`)},
	}})
}

func TestUsersAndTeamsForbidden(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		json.NewEncoder(w).Encode(map[string]any{"errors": []map[string]any{{"message": "No permission.", "code": 11}}})
	}))
	defer server.Close()
	forbidden := func(kind string) *regexp.Regexp {
		return regexp.MustCompile(`(?s)Could not list ` + kind + `.*HTTP 403.*requires a Backlog space administrator or\s+project administrator`)
	}
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: testFactories(server.Client()), Steps: []resource.TestStep{
		{Config: providerConfig(server.URL) + `data "backlog_users" "all" {}`, ExpectError: forbidden("users")},
		{Config: providerConfig(server.URL) + `data "backlog_teams" "all" {}`, ExpectError: forbidden("teams")},
	}})
}
