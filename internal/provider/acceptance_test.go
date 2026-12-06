package provider

// Live acceptance tests. They run only when TF_ACC is set and both
// BACKLOG_ACC_BASE_URL and BACKLOG_ACC_API_KEY are set. They never read
// BACKLOG_BASE_URL or BACKLOG_API_KEY. Run them only against a dedicated
// verification space; see README.md, "Live acceptance tests".

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/matsuzj/terraform-provider-backlog/internal/client"
)

const (
	testAccBaseURLEnv       = "BACKLOG_ACC_BASE_URL"
	testAccAPIKeyEnv        = "BACKLOG_ACC_API_KEY"
	testAccUserIDEnv        = "BACKLOG_ACC_USER_ID"
	testAccTeamIDEnv        = "BACKLOG_ACC_TEAM_ID"
	testAccProjectKeyPrefix = "TFACC_"
	testAccNamePrefix       = "tfacc-"
)

// testAccCredentials reads only BACKLOG_ACC_BASE_URL and BACKLOG_ACC_API_KEY.
func testAccCredentials() (baseURL, apiKey string, err error) {
	baseURL = strings.TrimSpace(os.Getenv(testAccBaseURLEnv))
	apiKey = strings.TrimSpace(os.Getenv(testAccAPIKeyEnv))
	var missing []string
	if baseURL == "" {
		missing = append(missing, testAccBaseURLEnv)
	}
	if apiKey == "" {
		missing = append(missing, testAccAPIKeyEnv)
	}
	if len(missing) > 0 {
		return "", "", fmt.Errorf("live acceptance tests require %s; BACKLOG_BASE_URL and BACKLOG_API_KEY are never used", strings.Join(missing, " and "))
	}
	// The values are embedded in Terraform configuration, where "${" and "%{"
	// start template sequences. An evaluated sequence could turn the value
	// into null and let the provider fall back to BACKLOG_BASE_URL or
	// BACKLOG_API_KEY, so reject them. The error names only the variable.
	for _, v := range []struct{ name, value string }{
		{testAccBaseURLEnv, baseURL},
		{testAccAPIKeyEnv, apiKey},
	} {
		if strings.Contains(v.value, "${") || strings.Contains(v.value, "%{") {
			return "", "", fmt.Errorf("%s must not contain \"${\" or \"%%{\"", v.name)
		}
	}
	return baseURL, apiKey, nil
}

func testAccPreCheck(t *testing.T) {
	t.Helper()
	if _, _, err := testAccCredentials(); err != nil {
		t.Fatal(err)
	}
	// The final destroy runs against the configuration already in the working
	// directory, which normally contains the BACKLOG_ACC_* credentials. As a
	// safeguard in case a provider block lacks them, clear BACKLOG_BASE_URL and
	// BACKLOG_API_KEY for the rest of the test. The provider treats an empty
	// variable as unset, so Configure stops with an error before calling the
	// API and never reaches a production space. t.Setenv restores the values
	// when the test ends.
	t.Setenv("BACKLOG_BASE_URL", "")
	t.Setenv("BACKLOG_API_KEY", "")
}

// testAccOptionalID returns the canonical decimal form of the optional ID in
// the named variable. It skips the test when the variable is unset, and also
// when TF_ACC is unset, so that an invalid value never fails a normal go test.
func testAccOptionalID(t *testing.T, name string) string {
	t.Helper()
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		t.Skipf("%s is not set", name)
	}
	if os.Getenv(resource.EnvTfAcc) == "" {
		t.Skipf("%s is not set", resource.EnvTfAcc)
	}
	id, err := testAccParseOptionalID(name, value)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// testAccParseOptionalID checks that value is a positive integer and returns
// it in the canonical form Terraform keeps in state, such as "123" for "00123".
func testAccParseOptionalID(name, value string) (string, error) {
	n, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return "", fmt.Errorf("%s must be a numeric ID: %w", name, err)
	}
	if n <= 0 {
		return "", fmt.Errorf("%s must be a positive ID, got %d", name, n)
	}
	return strconv.FormatInt(n, 10), nil
}

func testAccProviderFactories() map[string]func() (tfprotov6.ProviderServer, error) {
	return map[string]func() (tfprotov6.ProviderServer, error){"backlog": providerserver.NewProtocol6WithError(&backlogProvider{version: "acctest"})}
}

func testAccProviderConfig() string {
	baseURL, apiKey, _ := testAccCredentials()
	return fmt.Sprintf(`provider "backlog" {
  base_url = %s
  api_key  = %s
}
`, strconv.Quote(baseURL), strconv.Quote(apiKey))
}

func testAccProjectKey() string {
	return testAccProjectKeyPrefix + acctest.RandStringFromCharSet(3, "ABCDEFGHIJKLMNOPQRSTUVWXYZ")
}

func testAccProjectConfig(key, name string) string {
	return testAccProviderConfig() + fmt.Sprintf(`
resource "backlog_project" "test" {
  project_key = %s
  name        = %s
}
`, strconv.Quote(key), strconv.Quote(name))
}

// testAccAPIClient builds a client from BACKLOG_ACC_BASE_URL and
// BACKLOG_ACC_API_KEY only.
func testAccAPIClient() (*client.Client, error) {
	baseURL, apiKey, err := testAccCredentials()
	if err != nil {
		return nil, err
	}
	return client.New(baseURL, apiKey)
}

func testAccCheckProjectDestroyed(s *terraform.State) error {
	apiClient, err := testAccAPIClient()
	if err != nil {
		return err
	}
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "backlog_project" {
			continue
		}
		_, err := apiClient.GetProject(context.Background(), rs.Primary.ID)
		if errors.Is(err, client.ErrNotFound) {
			continue
		}
		if err != nil {
			return fmt.Errorf("checking project %s: %w", rs.Primary.ID, err)
		}
		return fmt.Errorf("project %s still exists", rs.Primary.ID)
	}
	return nil
}

// testAccStateProjectID returns the numeric ID of backlog_project.test in s.
func testAccStateProjectID(s *terraform.State) (int64, error) {
	rs, ok := s.RootModule().Resources["backlog_project.test"]
	if !ok {
		return 0, errors.New("backlog_project.test not found in state")
	}
	id, err := strconv.ParseInt(rs.Primary.Attributes["id"], 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("backlog_project.test has an invalid id %q in state", rs.Primary.Attributes["id"])
	}
	return id, nil
}

// testAccCaptureAttr copies an attribute from the current state into dst, so
// that a later step can compare against the value after the resource has left
// the state.
func testAccCaptureAttr(dst *string, address, attr string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[address]
		if !ok {
			return fmt.Errorf("%s not found in state", address)
		}
		value := rs.Primary.Attributes[attr]
		if value == "" {
			return fmt.Errorf("%s has no %s in state", address, attr)
		}
		*dst = value
		return nil
	}
}

// testAccCheckProjectRemains checks that backlog_project.test still has the
// ID captured in an earlier step and that Backlog still returns the project.
func testAccCheckProjectRemains(projectID *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		id, err := testAccStateProjectID(s)
		if err != nil {
			return err
		}
		if got := strconv.FormatInt(id, 10); got != *projectID {
			return fmt.Errorf("backlog_project.test changed from %s to %s", *projectID, got)
		}
		apiClient, err := testAccAPIClient()
		if err != nil {
			return err
		}
		if _, err := apiClient.GetProject(context.Background(), *projectID); err != nil {
			return fmt.Errorf("project %s must remain: %w", *projectID, err)
		}
		return nil
	}
}

// testAccCheckChildAbsent asks Backlog for a collection of backlog_project.test
// and checks that no entry has the ID captured in an earlier step, nor the
// given name when name is not empty.
func testAccCheckChildAbsent(collection client.ProjectCollection, id *string, name string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		projectID, err := testAccStateProjectID(s)
		if err != nil {
			return err
		}
		if *id == "" {
			return fmt.Errorf("no %s ID was captured before removal", collection)
		}
		apiClient, err := testAccAPIClient()
		if err != nil {
			return err
		}
		objects, err := apiClient.ListChildren(context.Background(), collection, projectID)
		if err != nil {
			return fmt.Errorf("listing %s of project %d: %w", collection, projectID, err)
		}
		for _, obj := range objects {
			got, err := obj.ID()
			if err != nil {
				return fmt.Errorf("listing %s of project %d: %w", collection, projectID, err)
			}
			if strconv.FormatInt(got, 10) == *id {
				return fmt.Errorf("%s of project %d still contains ID %s", collection, projectID, *id)
			}
			if name == "" {
				continue
			}
			var gotName string
			if raw, ok := obj["name"]; ok && json.Unmarshal(raw, &gotName) == nil && gotName == name {
				return fmt.Errorf("%s of project %d still contains name %q", collection, projectID, name)
			}
		}
		return nil
	}
}

// testAccGitFeatureUnavailable reports whether err shows that the space cannot
// use Git. It returns true only for an HTTP 403 APIError that has at least one
// error detail, where every detail has code 5 and a message containing
// "featureRestricted" (for example msg.featureRestrictedError.title.git).
// For any other non-nil error, including a 403 that also carries another code
// or another message, it returns false and the original error.
func testAccGitFeatureUnavailable(err error) (bool, error) {
	if err == nil {
		return false, nil
	}
	var apiErr *client.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusForbidden || len(apiErr.Errors) == 0 {
		return false, err
	}
	for _, detail := range apiErr.Errors {
		if detail.Code != 5 || !strings.Contains(detail.Message, "featureRestricted") {
			return false, err
		}
	}
	return true, nil
}

// testAccCheckGitAvailability lists the Git repositories of
// backlog_project.test and sets *unavailable when the space cannot use Git.
// Any other error fails the step.
func testAccCheckGitAvailability(unavailable *bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		projectID, err := testAccStateProjectID(s)
		if err != nil {
			return err
		}
		apiClient, err := testAccAPIClient()
		if err != nil {
			return err
		}
		_, listErr := apiClient.ListChildren(context.Background(), client.GitRepositories, projectID)
		skip, err := testAccGitFeatureUnavailable(listErr)
		if err != nil {
			return fmt.Errorf("listing Git repositories of project %d: %w", projectID, err)
		}
		*unavailable = skip
		return nil
	}
}

func TestUnitAccCredentialsIgnoreProductionEnvironment(t *testing.T) {
	t.Setenv("BACKLOG_BASE_URL", "https://example.invalid")
	t.Setenv("BACKLOG_API_KEY", "dummy-production-key")
	t.Setenv(testAccBaseURLEnv, "")
	t.Setenv(testAccAPIKeyEnv, "")
	baseURL, apiKey, err := testAccCredentials()
	if err == nil {
		t.Fatalf("expected an error, got base URL %q and API key %q", baseURL, apiKey)
	}
	if baseURL != "" || apiKey != "" {
		t.Fatalf("credentials must be empty on error, got base URL %q and API key %q", baseURL, apiKey)
	}
}

func TestUnitAccCredentialsRejectTemplateSequences(t *testing.T) {
	const okURL = "https://example.invalid"
	const okKey = "dummy-acc-key"
	tests := []struct {
		name    string
		baseURL string
		apiKey  string
		wantErr string
	}{
		{name: "dollar sequence in base_url", baseURL: "https://${var.x}.invalid", apiKey: okKey, wantErr: testAccBaseURLEnv},
		{name: "dollar sequence in api_key", baseURL: okURL, apiKey: "dummy${var.x}", wantErr: testAccAPIKeyEnv},
		{name: "percent sequence", baseURL: okURL, apiKey: "dummy%{if true}x%{endif}", wantErr: testAccAPIKeyEnv},
		{name: "plain values", baseURL: okURL, apiKey: okKey},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(testAccBaseURLEnv, tt.baseURL)
			t.Setenv(testAccAPIKeyEnv, tt.apiKey)
			baseURL, apiKey, err := testAccCredentials()
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if baseURL != tt.baseURL || apiKey != tt.apiKey {
					t.Fatalf("got base URL %q and API key %q", baseURL, apiKey)
				}
				return
			}
			if err == nil {
				t.Fatal("expected an error")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("error %q does not name %s", err, tt.wantErr)
			}
			if strings.Contains(err.Error(), tt.baseURL) || strings.Contains(err.Error(), tt.apiKey) {
				t.Fatalf("error %q contains a credential value", err)
			}
			if baseURL != "" || apiKey != "" {
				t.Fatalf("credentials must be empty on error, got base URL %q and API key %q", baseURL, apiKey)
			}
		})
	}
}

func TestUnitAccPreCheckClearsProductionEnvironment(t *testing.T) {
	t.Setenv("BACKLOG_BASE_URL", "https://example.invalid")
	t.Setenv("BACKLOG_API_KEY", "dummy-production-key")
	t.Setenv(testAccBaseURLEnv, "https://acc.example.invalid")
	t.Setenv(testAccAPIKeyEnv, "dummy-acc-key")
	testAccPreCheck(t)
	for _, name := range []string{"BACKLOG_BASE_URL", "BACKLOG_API_KEY"} {
		if v, ok := os.LookupEnv(name); !ok || v != "" {
			t.Fatalf("%s must be set to an empty string after testAccPreCheck", name)
		}
	}
}

func TestUnitAccParseOptionalID(t *testing.T) {
	tests := []struct {
		value   string
		want    string
		wantErr bool
	}{
		{value: "123", want: "123"},
		{value: "00123", want: "123"},
		{value: "0", wantErr: true},
		{value: "000", wantErr: true},
		{value: "-1", wantErr: true},
		{value: "abc", wantErr: true},
		{value: "1.5", wantErr: true},
	}
	for _, tt := range tests {
		got, err := testAccParseOptionalID(testAccUserIDEnv, tt.value)
		if tt.wantErr {
			if err == nil {
				t.Errorf("value %q: expected an error, got %q", tt.value, got)
			} else if !strings.Contains(err.Error(), testAccUserIDEnv) {
				t.Errorf("value %q: error %q does not name %s", tt.value, err, testAccUserIDEnv)
			}
			continue
		}
		if err != nil {
			t.Errorf("value %q: unexpected error: %v", tt.value, err)
			continue
		}
		if got != tt.want {
			t.Errorf("value %q: got %q, want %q", tt.value, got, tt.want)
		}
	}
}

func TestUnitAccGitFeatureUnavailable(t *testing.T) {
	const restrictedMessage = "msg.featureRestrictedError.title.git"
	gitRestricted := &client.APIError{StatusCode: http.StatusForbidden, Errors: []client.ErrorDetail{{Message: restrictedMessage, Code: 5}}}
	tests := []struct {
		name     string
		err      error
		wantSkip bool
		wantErr  bool
	}{
		{name: "no error"},
		{name: "403 with code 5 and featureRestricted message", err: gitRestricted, wantSkip: true},
		{name: "wrapped 403 with code 5 and featureRestricted message", err: fmt.Errorf("listing: %w", gitRestricted), wantSkip: true},
		{name: "403 with featureRestricted code 5 and code 11", err: &client.APIError{StatusCode: http.StatusForbidden, Errors: []client.ErrorDetail{{Message: restrictedMessage, Code: 5}, {Code: 11}}}, wantErr: true},
		{name: "403 with code 5 and another message", err: &client.APIError{StatusCode: http.StatusForbidden, Errors: []client.ErrorDetail{{Message: "msg.noPermission", Code: 5}}}, wantErr: true},
		{name: "403 with code 5 and empty message", err: &client.APIError{StatusCode: http.StatusForbidden, Errors: []client.ErrorDetail{{Code: 5}}}, wantErr: true},
		{name: "403 with code 11 only", err: &client.APIError{StatusCode: http.StatusForbidden, Errors: []client.ErrorDetail{{Code: 11}}}, wantErr: true},
		{name: "403 without details", err: &client.APIError{StatusCode: http.StatusForbidden}, wantErr: true},
		{name: "400 with code 5 and featureRestricted message", err: &client.APIError{StatusCode: http.StatusBadRequest, Errors: []client.ErrorDetail{{Message: restrictedMessage, Code: 5}}}, wantErr: true},
		{name: "500 with code 5 and featureRestricted message", err: &client.APIError{StatusCode: http.StatusInternalServerError, Errors: []client.ErrorDetail{{Message: restrictedMessage, Code: 5}}}, wantErr: true},
		{name: "not an APIError", err: errors.New("send Backlog request: connection refused"), wantErr: true},
		{name: "ErrForbidden sentinel without APIError", err: client.ErrForbidden, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			skip, err := testAccGitFeatureUnavailable(tt.err)
			if skip != tt.wantSkip {
				t.Errorf("skip = %t, want %t", skip, tt.wantSkip)
			}
			if tt.wantErr {
				if !errors.Is(err, tt.err) {
					t.Errorf("error = %v, want %v", err, tt.err)
				}
			} else if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestAccProject_basic(t *testing.T) {
	suffix := acctest.RandStringFromCharSet(3, "ABCDEFGHIJKLMNOPQRSTUVWXYZ")
	key := testAccProjectKeyPrefix + suffix
	updatedKey := key + "U"
	name := testAccNamePrefix + strings.ToLower(suffix)
	updatedName := name + "-updated"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProviderFactories(),
		CheckDestroy:             testAccCheckProjectDestroyed,
		Steps: []resource.TestStep{
			{
				Config: testAccProjectConfig(key, name),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("backlog_project.test", "id"),
					resource.TestCheckResourceAttr("backlog_project.test", "project_key", key),
					resource.TestCheckResourceAttr("backlog_project.test", "name", name),
				),
			},
			{
				Config: testAccProjectConfig(updatedKey, updatedName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction("backlog_project.test", plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("backlog_project.test", "project_key", updatedKey),
					resource.TestCheckResourceAttr("backlog_project.test", "name", updatedName),
				),
			},
			{
				ResourceName: "backlog_project.test",
				ImportState:  true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					rs, ok := s.RootModule().Resources["backlog_project.test"]
					if !ok {
						return "", errors.New("backlog_project.test not found in state")
					}
					id := rs.Primary.Attributes["id"]
					if _, err := strconv.ParseInt(id, 10, 64); err != nil {
						return "", fmt.Errorf("project id %q is not numeric: %w", id, err)
					}
					return id, nil
				},
				ImportStateVerify: true,
			},
		},
	})
}

func testAccChildrenConfig(key, name string, versionArchived bool) string {
	return testAccProjectConfig(key, name) + fmt.Sprintf(`
resource "backlog_project_category" "test" {
  project_id = backlog_project.test.id
  name       = "tfacc-category"
}

resource "backlog_project_version" "test" {
  project_id = backlog_project.test.id
  name       = "tfacc-version"
  archived   = %t
}

resource "backlog_project_status" "test" {
  project_id           = backlog_project.test.id
  name                 = "tfacc-status"
  color                = "#868cb7"
  substitute_status_id = 2
}

resource "backlog_project_status_order" "test" {
  project_id = backlog_project_status.test.project_id
  status_ids = [1, 2, backlog_project_status.test.id, 3, 4]
}

data "backlog_project_issue_types" "defaults" {
  project_id = backlog_project.test.id
}

resource "backlog_issue_type" "test" {
  project_id               = backlog_project.test.id
  name                     = "tfacc-issue-type"
  color                    = "#e30000"
  # The type created by this test can come first after apply, so exclude it and use min, which does not depend on the list order.
  substitute_issue_type_id = min([for t in data.backlog_project_issue_types.defaults.items : t.id if t.name != "tfacc-issue-type"]...)
}

resource "backlog_custom_field" "test" {
  project_id = backlog_project.test.id
  name       = "tfacc-field"
  type_id    = 1
}

resource "backlog_webhook" "test" {
  project_id = backlog_project.test.id
  name       = "tfacc-webhook"
  hook_url   = "https://example.com/tfacc-webhook"
  # Subscribe only to issue_created (ID 1). The test never creates an issue,
  # so later steps (such as the version update) send nothing to example.com.
  all_event         = false
  activity_type_ids = [1]
}

data "backlog_project_categories" "test" {
  project_id = backlog_project.test.id
  depends_on = [backlog_project_category.test]
}

data "backlog_project_versions" "test" {
  project_id = backlog_project.test.id
  depends_on = [backlog_project_version.test]
}

data "backlog_project_statuses" "test" {
  project_id = backlog_project.test.id
  depends_on = [backlog_project_status_order.test]
}

data "backlog_project_issue_types" "test" {
  project_id = backlog_project.test.id
  depends_on = [backlog_issue_type.test]
}

data "backlog_project_custom_fields" "test" {
  project_id = backlog_project.test.id
  depends_on = [backlog_custom_field.test]
}

data "backlog_project_webhooks" "test" {
  project_id = backlog_project.test.id
  depends_on = [backlog_webhook.test]
}
`, versionArchived)
}

func TestAccProjectChildren_basic(t *testing.T) {
	key := testAccProjectKey()
	name := testAccNamePrefix + strings.ToLower(key)
	var projectID, categoryID, versionID, statusID, issueTypeID, customFieldID, webhookID string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProviderFactories(),
		CheckDestroy:             testAccCheckProjectDestroyed,
		Steps: []resource.TestStep{
			{
				Config: testAccChildrenConfig(key, name, false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("backlog_project_category.test", "name", "tfacc-category"),
					resource.TestCheckResourceAttr("backlog_project_version.test", "archived", "false"),
					resource.TestCheckResourceAttr("backlog_project_version.test", "observed_archived", "false"),
					resource.TestCheckResourceAttr("backlog_project_status.test", "name", "tfacc-status"),
					resource.TestCheckResourceAttr("backlog_project_status_order.test", "status_ids.#", "5"),
					resource.TestCheckResourceAttrPair("backlog_project_status_order.test", "status_ids.2", "backlog_project_status.test", "id"),
					resource.TestCheckResourceAttr("backlog_issue_type.test", "name", "tfacc-issue-type"),
					resource.TestCheckResourceAttr("backlog_custom_field.test", "type_id", "1"),
					resource.TestCheckResourceAttr("backlog_webhook.test", "name", "tfacc-webhook"),
					resource.TestCheckResourceAttr("backlog_webhook.test", "all_event", "false"),
					resource.TestCheckResourceAttr("backlog_webhook.test", "activity_type_ids.#", "1"),
					resource.TestCheckTypeSetElemAttr("backlog_webhook.test", "activity_type_ids.*", "1"),
					resource.TestCheckTypeSetElemNestedAttrs("data.backlog_project_categories.test", "items.*", map[string]string{"name": "tfacc-category"}),
					resource.TestCheckTypeSetElemNestedAttrs("data.backlog_project_versions.test", "items.*", map[string]string{"name": "tfacc-version"}),
					resource.TestCheckTypeSetElemNestedAttrs("data.backlog_project_statuses.test", "items.*", map[string]string{"name": "tfacc-status"}),
					resource.TestCheckTypeSetElemNestedAttrs("data.backlog_project_issue_types.test", "items.*", map[string]string{"name": "tfacc-issue-type"}),
					resource.TestCheckTypeSetElemNestedAttrs("data.backlog_project_custom_fields.test", "items.*", map[string]string{"name": "tfacc-field"}),
					resource.TestCheckTypeSetElemNestedAttrs("data.backlog_project_webhooks.test", "items.*", map[string]string{"name": "tfacc-webhook"}),
				),
			},
			{
				Config: testAccChildrenConfig(key, name, true),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction("backlog_project_version.test", plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("backlog_project_version.test", "archived", "true"),
					resource.TestCheckResourceAttr("backlog_project_version.test", "observed_archived", "true"),
					testAccCaptureAttr(&projectID, "backlog_project.test", "id"),
					testAccCaptureAttr(&categoryID, "backlog_project_category.test", "id"),
					testAccCaptureAttr(&versionID, "backlog_project_version.test", "id"),
					testAccCaptureAttr(&statusID, "backlog_project_status.test", "id"),
					testAccCaptureAttr(&issueTypeID, "backlog_issue_type.test", "id"),
					testAccCaptureAttr(&customFieldID, "backlog_custom_field.test", "id"),
					testAccCaptureAttr(&webhookID, "backlog_webhook.test", "id"),
				),
			},
			{
				// Remove every child resource and data source but keep the project.
				Config: testAccProjectConfig(key, name),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("backlog_project.test", plancheck.ResourceActionNoop),
						plancheck.ExpectResourceAction("backlog_project_category.test", plancheck.ResourceActionDestroy),
						plancheck.ExpectResourceAction("backlog_project_version.test", plancheck.ResourceActionDestroy),
						plancheck.ExpectResourceAction("backlog_project_status.test", plancheck.ResourceActionDestroy),
						plancheck.ExpectResourceAction("backlog_project_status_order.test", plancheck.ResourceActionDestroy),
						plancheck.ExpectResourceAction("backlog_issue_type.test", plancheck.ResourceActionDestroy),
						plancheck.ExpectResourceAction("backlog_custom_field.test", plancheck.ResourceActionDestroy),
						plancheck.ExpectResourceAction("backlog_webhook.test", plancheck.ResourceActionDestroy),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckProjectRemains(&projectID),
					testAccCheckChildAbsent(client.Categories, &categoryID, "tfacc-category"),
					testAccCheckChildAbsent(client.Versions, &versionID, "tfacc-version"),
					testAccCheckChildAbsent(client.Statuses, &statusID, "tfacc-status"),
					testAccCheckChildAbsent(client.IssueTypes, &issueTypeID, "tfacc-issue-type"),
					testAccCheckChildAbsent(client.CustomFields, &customFieldID, "tfacc-field"),
					testAccCheckChildAbsent(client.Webhooks, &webhookID, "tfacc-webhook"),
				),
			},
		},
	})
}

func TestAccProjectUser_basic(t *testing.T) {
	userID := testAccOptionalID(t, testAccUserIDEnv)
	key := testAccProjectKey()
	projectConfig := testAccProjectConfig(key, testAccNamePrefix+strings.ToLower(key))
	var projectID, memberID string
	config := projectConfig + fmt.Sprintf(`
resource "backlog_project_user" "test" {
  project_id = backlog_project.test.id
  user_id    = %s
}

data "backlog_project_users" "test" {
  project_id = backlog_project.test.id
  depends_on = [backlog_project_user.test]
}
`, userID)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProviderFactories(),
		CheckDestroy:             testAccCheckProjectDestroyed,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("backlog_project_user.test", "user_id", userID),
					resource.TestCheckTypeSetElemNestedAttrs("data.backlog_project_users.test", "items.*", map[string]string{"id": userID}),
					testAccCaptureAttr(&projectID, "backlog_project.test", "id"),
					testAccCaptureAttr(&memberID, "backlog_project_user.test", "user_id"),
				),
			},
			{
				// Remove the membership but keep the project.
				Config: projectConfig,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("backlog_project.test", plancheck.ResourceActionNoop),
						plancheck.ExpectResourceAction("backlog_project_user.test", plancheck.ResourceActionDestroy),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckProjectRemains(&projectID),
					testAccCheckChildAbsent(client.Members, &memberID, ""),
				),
			},
		},
	})
}

func TestAccProjectAdministrator_basic(t *testing.T) {
	userID := testAccOptionalID(t, testAccUserIDEnv)
	key := testAccProjectKey()
	projectConfig := testAccProjectConfig(key, testAccNamePrefix+strings.ToLower(key))
	var projectID, memberID, administratorID string
	config := projectConfig + fmt.Sprintf(`
resource "backlog_project_user" "test" {
  project_id = backlog_project.test.id
  user_id    = %s
}

resource "backlog_project_administrator" "test" {
  project_id = backlog_project_user.test.project_id
  user_id    = backlog_project_user.test.user_id
}

data "backlog_project_administrators" "test" {
  project_id = backlog_project.test.id
  depends_on = [backlog_project_administrator.test]
}
`, userID)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProviderFactories(),
		CheckDestroy:             testAccCheckProjectDestroyed,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("backlog_project_administrator.test", "user_id", userID),
					resource.TestCheckTypeSetElemNestedAttrs("data.backlog_project_administrators.test", "items.*", map[string]string{"id": userID}),
					testAccCaptureAttr(&projectID, "backlog_project.test", "id"),
					testAccCaptureAttr(&memberID, "backlog_project_user.test", "user_id"),
					testAccCaptureAttr(&administratorID, "backlog_project_administrator.test", "user_id"),
				),
			},
			{
				// Remove the administrator and the membership but keep the project.
				Config: projectConfig,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("backlog_project.test", plancheck.ResourceActionNoop),
						plancheck.ExpectResourceAction("backlog_project_administrator.test", plancheck.ResourceActionDestroy),
						plancheck.ExpectResourceAction("backlog_project_user.test", plancheck.ResourceActionDestroy),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckProjectRemains(&projectID),
					testAccCheckChildAbsent(client.Administrators, &administratorID, ""),
					testAccCheckChildAbsent(client.Members, &memberID, ""),
				),
			},
		},
	})
}

func TestAccProjectTeam_basic(t *testing.T) {
	teamID := testAccOptionalID(t, testAccTeamIDEnv)
	key := testAccProjectKey()
	projectConfig := testAccProjectConfig(key, testAccNamePrefix+strings.ToLower(key))
	var projectID, stateTeamID string
	config := projectConfig + fmt.Sprintf(`
resource "backlog_project_team" "test" {
  project_id = backlog_project.test.id
  team_id    = %s
}

data "backlog_project_teams" "test" {
  project_id = backlog_project.test.id
  depends_on = [backlog_project_team.test]
}
`, teamID)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProviderFactories(),
		CheckDestroy:             testAccCheckProjectDestroyed,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("backlog_project_team.test", "team_id", teamID),
					resource.TestCheckTypeSetElemNestedAttrs("data.backlog_project_teams.test", "items.*", map[string]string{"id": teamID}),
					testAccCaptureAttr(&projectID, "backlog_project.test", "id"),
					testAccCaptureAttr(&stateTeamID, "backlog_project_team.test", "team_id"),
				),
			},
			{
				// Remove the team membership but keep the project.
				Config: projectConfig,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("backlog_project.test", plancheck.ResourceActionNoop),
						plancheck.ExpectResourceAction("backlog_project_team.test", plancheck.ResourceActionDestroy),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckProjectRemains(&projectID),
					testAccCheckChildAbsent(client.Teams, &stateTeamID, ""),
				),
			},
		},
	})
}

func TestAccSpaceDataSources_basic(t *testing.T) {
	key := testAccProjectKey()
	config := testAccProjectConfig(key, testAccNamePrefix+strings.ToLower(key)) + `
data "backlog_projects" "test" {
  all        = true
  depends_on = [backlog_project.test]
}

data "backlog_project" "test" {
  project_key = backlog_project.test.project_key
}

data "backlog_users" "test" {}

data "backlog_teams" "test" {}
`

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProviderFactories(),
		CheckDestroy:             testAccCheckProjectDestroyed,
		Steps: []resource.TestStep{{
			Config: config,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckTypeSetElemNestedAttrs("data.backlog_projects.test", "projects.*", map[string]string{"project_key": key}),
				resource.TestCheckResourceAttrPair("data.backlog_project.test", "id", "backlog_project.test", "id"),
				resource.TestCheckResourceAttrSet("data.backlog_users.test", "items.0.id"),
				resource.TestCheckResourceAttrSet("data.backlog_teams.test", "items.#"),
			),
		}},
	})
}

// TestAccGitRepositories_basic is skipped, after cleanup, in a space that
// cannot use Git (HTTP 403 with error code 5). Any other error fails it.
func TestAccGitRepositories_basic(t *testing.T) {
	key := testAccProjectKey()
	projectConfig := testAccProjectConfig(key, testAccNamePrefix+strings.ToLower(key))
	gitConfig := projectConfig + `
data "backlog_git_repositories" "test" {
  project_id = backlog_project.test.id
}
`
	var gitUnavailable bool

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProviderFactories(),
		CheckDestroy:             testAccCheckProjectDestroyed,
		Steps: []resource.TestStep{
			{
				Config: projectConfig,
				Check:  testAccCheckGitAvailability(&gitUnavailable),
			},
			{
				SkipFunc: func() (bool, error) { return gitUnavailable, nil },
				Config:   gitConfig,
				Check:    resource.TestCheckResourceAttr("data.backlog_git_repositories.test", "repositories.#", "0"),
			},
		},
	})

	// resource.Test has returned, so the project has been destroyed and
	// CheckDestroy has run.
	if gitUnavailable && !t.Failed() {
		t.Skip("the verification space cannot use Git (HTTP 403, code 5)")
	}
}
