package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestGitRepositoryLookups(t *testing.T) {
	repo := map[string]any{"id": 9, "name": "my repo", "hookUrl": "https://example.invalid/private", "httpUrl": "https://example.invalid/app.git", "sshUrl": "git@example.invalid:app.git"}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("unexpected %s", r.Method)
		}
		switch r.URL.EscapedPath() {
		case "/api/v2/projects/7/git/repositories":
			json.NewEncoder(w).Encode([]any{repo, map[string]any{"id": 10, "name": "other", "hookUrl": nil}})
		case "/api/v2/projects/8/git/repositories":
			json.NewEncoder(w).Encode([]any{})
		case "/api/v2/projects/7/git/repositories/my%20repo", "/api/v2/projects/7/git/repositories/9":
			json.NewEncoder(w).Encode(repo)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	config := func(selector string) string {
		return providerConfig(server.URL) + fmt.Sprintf(`
data "backlog_git_repositories" "all" { project_id = 7 }
data "backlog_git_repositories" "empty" { project_id = 8 }
data "backlog_git_repository" "one" {
  project_id = 7
  %s
}
`, selector)
	}
	check := resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckResourceAttr("data.backlog_git_repositories.all", "repositories.0.hook_configured", "true"),
		resource.TestCheckResourceAttr("data.backlog_git_repositories.all", "repositories.1.hook_configured", "false"),
		resource.TestCheckResourceAttr("data.backlog_git_repositories.empty", "repositories.#", "0"),
		resource.TestCheckResourceAttr("data.backlog_git_repository.one", "id", "9"),
		resource.TestCheckResourceAttr("data.backlog_git_repository.one", "ssh_url", "git@example.invalid:app.git"),
	)
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: testFactories(server.Client()), Steps: []resource.TestStep{
		{Config: config(`name = "my repo"`), Check: check},
		{Config: config("id = 9"), Check: check},
		{Config: config("id = 9\n name = \"my repo\""), ExpectError: regexp.MustCompile("(?i)exactly one|only one")},
		{Config: config(""), ExpectError: regexp.MustCompile("(?i)exactly one|only one")},
		{Config: config("id = 12"), ExpectError: regexp.MustCompile("Could not read Git repository")},
		{Config: config("id = 9"), Check: check},
	}})
}
