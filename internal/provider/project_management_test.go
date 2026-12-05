package provider

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestProjectStatusOrderLifecycle(t *testing.T) {
	var mu sync.Mutex
	ids := []int{1, 2, 3, 9, 4}
	patches := 0
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch {
		case r.Method == "GET" && r.URL.Path == "/api/v2/projects/7/statuses":
		case r.Method == "PATCH" && r.URL.Path == "/api/v2/projects/7/statuses/updateDisplayOrder":
			patches++
			if err := r.ParseForm(); err != nil {
				t.Error(err)
			}
			ids = nil
			for _, raw := range r.PostForm["statusId[]"] {
				id, err := strconv.Atoi(raw)
				if err != nil {
					t.Error(err)
				}
				ids = append(ids, id)
			}
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
			return
		}
		var statuses []map[string]int
		for i := len(ids) - 1; i >= 0; i-- {
			statuses = append(statuses, map[string]int{"id": ids[i], "displayOrder": i * 1000})
		}
		json.NewEncoder(w).Encode(statuses)
	}))
	defer server.Close()
	config := func(order string) string {
		return providerConfig(server.URL) + "resource \"backlog_project_status_order\" \"test\" {\nproject_id = 7\nstatus_ids = " + order + "\n}"
	}
	const address = "backlog_project_status_order.test"
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: testFactories(server.Client()), Steps: []resource.TestStep{
		{Config: config("[1,9,2,3,4]"), Check: resource.TestCheckResourceAttr(address, "status_ids.1", "9")},
		{Config: config("[1,2,9,3,4]"), Check: resource.TestCheckResourceAttr(address, "status_ids.2", "9")},
		{ResourceName: address, ImportState: true, ImportStateId: "7", ImportStateVerify: true, ImportStateVerifyIdentifierAttribute: "project_id"},
	}})
	if patches != 2 {
		t.Errorf("got %d reorder requests", patches)
	}
}

func TestProjectsDataSource(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/api/v2/projects" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		if r.URL.RawQuery == "" {
			json.NewEncoder(w).Encode([]any{})
			return
		}
		if r.URL.RawQuery != "all=true&archived=false" {
			t.Errorf("unexpected filters %s", r.URL.RawQuery)
		}
		json.NewEncoder(w).Encode([]map[string]any{{"id": 7, "name": "Example", "projectKey": "EXAMPLE", "archived": false}})
	}))
	defer server.Close()
	const address = "data.backlog_projects.test"
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: testFactories(server.Client()), Steps: []resource.TestStep{
		{Config: providerConfig(server.URL) + "data \"backlog_projects\" \"test\" {}", Check: resource.TestCheckResourceAttr(address, "projects.#", "0")},
		{Config: providerConfig(server.URL) + "data \"backlog_projects\" \"test\" {\narchived = false\nall = true\n}", Check: resource.TestCheckResourceAttr(address, "projects.0.project_key", "EXAMPLE")},
	}})
}

func TestProjectIssueTypeLookup(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/api/v2/projects/7/issueTypes" || r.URL.RawQuery != "" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
		}
		json.NewEncoder(w).Encode([]map[string]any{{"id": 9, "name": "Bug", "templateDescription": "Bug report"}})
	}))
	defer server.Close()
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: testFactories(server.Client()), Steps: []resource.TestStep{
		{Config: providerConfig(server.URL) + `data "backlog_project_issue_types" "existing" { project_id = 7 }`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.backlog_project_issue_types.existing", "items.0.id", "9"),
				resource.TestCheckResourceAttr("data.backlog_project_issue_types.existing", "items.0.name", "Bug"))},
	}})
}
