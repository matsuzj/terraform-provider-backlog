package provider

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/matsuzj/terraform-provider-backlog/internal/client"
)

func TestVerifyCollectionClears(t *testing.T) {
	form := url.Values{"items[]": {""}}
	for _, raw := range []string{"null", `[{"name":"old"}]`, ""} {
		if verifyCollectionClears(form, client.ChildObject{"items": json.RawMessage(raw)}) == nil {
			t.Fatalf("unconfirmed clear accepted: %q", raw)
		}
	}
	if err := verifyCollectionClears(url.Values{}, client.ChildObject{}); err != nil {
		t.Fatal(err)
	}
}

func TestProjectChildrenLifecycle(t *testing.T) {
	tests := []struct{ name, collection, fields string }{
		{"project_category", "categories", "name = \"initial\""},
		{"project_version", "versions", "name = \"initial\"\n archived = true\n start_date = \"2026-01-01\""},
		{"project_status", "statuses", `name = "initial"
color = "#e87758"
substitute_status_id = 1`},
		{"project_administrator", "administrators", "user_id = 9"},
		{"project_team", "teams", "team_id = 9"},
		{"project_user", "users", "user_id = 9"},
		{"custom_field", "customFields", "name = \"initial\"\n type_id = 6\n items = [\"one\",\"two\"]\n applicable_issue_types = [4]\n required = true"},
		{"issue_type", "issueTypes", `name = "initial"
color = "#990000"
template_summary = "[Bug]"
template_description = "Steps"
substitute_issue_type_id = 8`},
		{"webhook", "webhooks", "name = \"initial\"\n hook_url = \"https://hooks.example/test\"\nactivity_type_ids = [2,1]"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			var object map[string]any
			var creates, deletes, updates int
			memberKey := map[string]string{"users": "userId", "teams": "teamId", "administrators": "userId"}[tc.collection]
			member := memberKey != ""
			collection := "/api/v2/projects/7/" + tc.collection
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				item := collection + "/9"
				wantPath := collection
				if r.Method == "PATCH" || (r.Method == "DELETE" && !member) || (r.Method == "GET" && tc.collection == "webhooks") {
					wantPath = item
				}
				if r.URL.Path != wantPath {
					t.Errorf("%s unexpected path %s", r.Method, r.URL.Path)
					http.NotFound(w, r)
					return
				}
				switch r.Method {
				case "GET":
					if tc.collection == "users" && r.URL.Query().Get("excludeGroupMembers") != "true" {
						t.Error("expected direct members only")
					}
					if tc.collection == "webhooks" {
						if object == nil {
							http.NotFound(w, r)
							return
						}
						json.NewEncoder(w).Encode(object)
						return
					}
					list := []map[string]any{}
					if object != nil {
						list = append(list, object)
					}
					json.NewEncoder(w).Encode(list)
					return
				case "DELETE":
					if tc.collection == "issueTypes" {
						body, err := io.ReadAll(r.Body)
						if err != nil || string(body) != "substituteIssueTypeId=8" {
							t.Errorf("unexpected issue type removal form %q: %v", body, err)
						}
					}
					if tc.collection == "statuses" {
						body, err := io.ReadAll(r.Body)
						if err != nil || string(body) != "substituteStatusId=1" {
							t.Errorf("wrong substitute status form %q: %v", body, err)
						}
					}
					if member {
						body := make([]byte, r.ContentLength)
						_, _ = r.Body.Read(body)
						if string(body) != memberKey+"=9" {
							t.Errorf("wrong removal form %s", body)
						}
					}
					deletes++
					object = nil
					w.WriteHeader(200)
					return
				case "POST":
					if object != nil {
						t.Error("duplicate create")
					}
					creates++
					object = map[string]any{"id": 9}
					if tc.collection == "versions" {
						object["archived"] = false
					}
				case "PATCH":
					updates++
					if tc.collection == "versions" && updates == 1 {
						http.Error(w, "archive unavailable", 503)
						return
					}
					if member || object == nil {
						t.Error("unexpected patch")
						http.Error(w, "unexpected patch", 400)
						return
					}
				default:
					http.Error(w, "method", 405)
					return
				}
				if err := r.ParseForm(); err != nil {
					t.Error(err)
				}
				if member && r.Form.Get(memberKey) != "9" {
					t.Error("missing user ID")
				}
				for key, values := range r.PostForm {
					switch key {
					case "items[]":
						items := []map[string]string{}
						for _, v := range values {
							if v == "" {
								continue
							}
							items = append(items, map[string]string{"name": v})
						}
						object["items"] = items
					case "activityTypeIds[]", "applicableIssueTypes[]":
						ids := []int{}
						for _, v := range values {
							if v == "" {
								continue
							}
							n, err := strconv.Atoi(v)
							if err != nil {
								t.Error(err)
							}
							ids = append(ids, n)
						}
						object[strings.TrimSuffix(key, "[]")] = ids
					case "typeId":
						n, _ := strconv.Atoi(values[0])
						object[key] = n
					case "archived", "required":
						if key == "archived" && r.Method == "POST" {
							t.Error("archived on create")
						}
						object[key] = values[0] == "true"
					case "userId":
					default:
						object[key] = values[0]
					}
				}
				json.NewEncoder(w).Encode(object)
			}))
			defer server.Close()
			address := "backlog_" + tc.name + ".test"
			config := providerConfig(server.URL) + fmt.Sprintf("resource %q \"test\" {\nproject_id = 7\n%s\n}", "backlog_"+tc.name, tc.fields)
			steps := []resource.TestStep{{Config: config, Check: resource.TestCheckResourceAttr(address, "id", "9")}}
			if tc.collection == "versions" {
				steps[0].ExpectNonEmptyPlan = true
				steps = append(steps, resource.TestStep{Config: config, Check: resource.TestCheckResourceAttr(address, "observed_archived", "true")})
			}
			if !member {
				steps = append(steps, resource.TestStep{Config: strings.Replace(config, "initial", "updated", 1), Check: resource.TestCheckResourceAttr(address, "name", "updated")})
			}
			if tc.collection == "customFields" || tc.collection == "webhooks" {
				clear := strings.NewReplacer("[1,2]", "[]", "[2,1]", "[]", "[\"one\",\"two\"]", "[]", "[4]", "[]").Replace(config)
				checks := []resource.TestCheckFunc{}
				attrs := []string{"activity_type_ids"}
				if tc.collection == "customFields" {
					attrs = []string{"items", "applicable_issue_types"}
				}
				for _, a := range attrs {
					checks = append(checks, resource.TestCheckResourceAttr(address, a+".#", "0"))
				}
				steps = append(steps, resource.TestStep{Config: clear, Check: resource.ComposeAggregateTestCheckFunc(checks...)})
			}
			importStep := resource.TestStep{ResourceName: address, ImportState: true, ImportStateId: "7/9", ImportStateVerify: true}
			if tc.collection == "statuses" {
				importStep.ImportStateVerifyIgnore = []string{"substitute_status_id"}
			}
			if tc.collection == "issueTypes" {
				updated := strings.NewReplacer(`"[Bug]"`, `""`, `"Steps"`, `"## Steps\n## Expected"`).Replace(config)
				steps = append(steps, resource.TestStep{Config: updated, Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(address, "template_summary", ""),
					resource.TestCheckResourceAttr(address, "template_description", "## Steps\n## Expected"),
				)})
				importStep.ImportStateVerifyIgnore = []string{"substitute_issue_type_id"}
			}
			if tc.collection == "webhooks" {
				named := strings.Replace(config, "activity_type_ids = [2,1]", `activity_types = ["git_push","pull_request_created"]`, 1)
				check := resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckTypeSetElemAttr(address, "activity_type_ids.*", "12"),
					resource.TestCheckTypeSetElemAttr(address, "activity_type_ids.*", "18"),
				)
				steps = append(steps, resource.TestStep{Config: named, Check: check}, importStep,
					resource.TestStep{Config: strings.Replace(named, `["git_push","pull_request_created"]`, "[]", 1), Check: resource.TestCheckResourceAttr(address, "activity_type_ids.#", "0")},
					resource.TestStep{Config: strings.Replace(config, "[2,1]", "[9001]", 1), Check: resource.TestCheckNoResourceAttr(address, "activity_types.#")},
					resource.TestStep{Config: strings.Replace(named, "git_push", "typo", 1), ExpectError: regexp.MustCompile("typo")},
					resource.TestStep{Config: strings.Replace(named, "activity_types =", "activity_type_ids = [1]\nactivity_types =", 1), ExpectError: regexp.MustCompile("(?i)conflict|cannot be")},
				)
				config = named // Exercise name-based creation following out-of-band deletion.
			}
			steps = append(steps, importStep)
			steps = append(steps, resource.TestStep{
				PreConfig: func() { mu.Lock(); object = nil; mu.Unlock() },
				Config:    config, Check: resource.TestCheckResourceAttr(address, "id", "9"),
			})
			resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: testFactories(server.Client()), Steps: steps})
			mu.Lock()
			defer mu.Unlock()
			if creates != 2 || deletes != 1 || (!member && updates == 0) {
				t.Errorf("unexpected lifecycle: POST=%d PATCH=%d DELETE=%d", creates, updates, deletes)
			}
		})
	}
}
