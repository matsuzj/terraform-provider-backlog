package provider

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestUserDataSource(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/api/v2/users" || r.URL.RawQuery != "" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
			http.NotFound(w, r)
			return
		}
		json.NewEncoder(w).Encode([]map[string]any{
			{"id": 41, "userId": "shared", "name": "First"},
			{"id": 42, "userId": "alice", "name": "Alice", "mailAddress": "alice@example.invalid"},
			{"id": 43, "userId": "shared", "name": "Second"},
		})
	}))
	defer server.Close()
	const address = "data.backlog_user.one"
	config := func(attributes string) string {
		return providerConfig(server.URL) + `data "backlog_user" "one" {
` + attributes + `
}`
	}
	check := resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckResourceAttr(address, "id", "42"),
		resource.TestCheckResourceAttr(address, "user_id", "alice"),
		resource.TestCheckResourceAttr(address, "name", "Alice"),
		resource.TestCheckNoResourceAttr(address, "mailAddress"),
		resource.TestCheckNoResourceAttr(address, "mail_address"),
	)
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: testFactories(server.Client()), Steps: []resource.TestStep{
		{Config: config("id = 42"), Check: check},
		{Config: config(`user_id = "alice"`), Check: check},
		{Config: config("id = 42\nuser_id = \"alice\""), ExpectError: regexp.MustCompile("(?i)exactly one|only one")},
		{Config: config(""), ExpectError: regexp.MustCompile("(?i)exactly one|only one")},
		{Config: config("id = 99"), ExpectError: regexp.MustCompile("No user matched id = 99")},
		{Config: config(`user_id = "Alice"`), ExpectError: regexp.MustCompile(`No user matched user_id = "Alice"`)},
		{Config: config(`user_id = "shared"`), ExpectError: regexp.MustCompile(`Multiple users matched user_id = "shared"`)},
	}})
}

func TestTeamDataSource(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		if r.Method != "GET" || r.URL.Path != "/api/v2/teams" || query.Get("count") != "100" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
			http.NotFound(w, r)
			return
		}
		switch query.Get("offset") {
		case "0":
			json.NewEncoder(w).Encode(teamPage(0, 100))
		case "100":
			json.NewEncoder(w).Encode([]map[string]any{
				{"id": 101, "name": "Engineering", "members": []map[string]any{{"id": 42, "mailAddress": "alice@example.invalid"}}},
				{"id": 102, "name": "team-1"},
			})
		default:
			t.Errorf("unexpected offset in %s", r.URL)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	const address = "data.backlog_team.one"
	config := func(attributes string) string {
		return providerConfig(server.URL) + `data "backlog_team" "one" {
` + attributes + `
}`
	}
	check := resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckResourceAttr(address, "id", "101"),
		resource.TestCheckResourceAttr(address, "name", "Engineering"),
		resource.TestCheckNoResourceAttr(address, "members.#"),
		resource.TestCheckNoResourceAttr(address, "members"),
	)
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: testFactories(server.Client()), Steps: []resource.TestStep{
		{Config: config("id = 101"), Check: check},
		{Config: config(`name = "Engineering"`), Check: check},
		{Config: config("id = 101\nname = \"Engineering\""), ExpectError: regexp.MustCompile("(?i)exactly one|only one")},
		{Config: config(""), ExpectError: regexp.MustCompile("(?i)exactly one|only one")},
		{Config: config("id = 103"), ExpectError: regexp.MustCompile("No team matched id = 103")},
		{Config: config(`name = "engineering"`), ExpectError: regexp.MustCompile(`No team matched name = "engineering"`)},
		{Config: config(`name = "team-1"`), ExpectError: regexp.MustCompile(`Multiple teams matched name = "team-1"`)},
	}})
}

func TestSpaceLookupForbidden(t *testing.T) {
	for _, kind := range []string{"user", "team"} {
		t.Run(kind, func(t *testing.T) {
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.URL.Path != "/api/v2/"+kind+"s" {
					t.Errorf("unexpected request %s %s", r.Method, r.URL)
					http.NotFound(w, r)
					return
				}
				w.WriteHeader(http.StatusForbidden)
				json.NewEncoder(w).Encode(map[string]any{"errors": []map[string]any{{"message": "No permission.", "code": 11}}})
			}))
			defer server.Close()
			resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: testFactories(server.Client()), Steps: []resource.TestStep{
				{Config: providerConfig(server.URL) + `data "backlog_` + kind + `" "one" { id = 1 }`,
					ExpectError: regexp.MustCompile(`(?s)Could not list ` + kind + `s.*HTTP 403.*requires a Backlog space administrator or\s+project administrator`)},
			}})
		})
	}
}
