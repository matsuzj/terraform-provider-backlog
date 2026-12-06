package provider

import (
	"context"
	"sort"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

func TestProviderSchemaDescriptions(t *testing.T) {
	server := providerserver.NewProtocol6(New("test")())()
	resp, err := server.GetProviderSchema(context.Background(), &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatalf("GetProviderSchema returned error: %v", err)
	}
	for _, d := range resp.Diagnostics {
		t.Errorf("GetProviderSchema diagnostic: %s: %s", d.Summary, d.Detail)
	}
	if got := len(resp.ResourceSchemas); got != 11 {
		t.Errorf("expected 11 resources, got %d", got)
	}
	if got := len(resp.DataSourceSchemas); got != 15 {
		t.Errorf("expected 15 data sources, got %d", got)
	}

	var missing []string
	missing = append(missing, missingDescriptions("provider", resp.Provider.Block)...)
	for name, s := range resp.ResourceSchemas {
		missing = append(missing, missingDescriptions("resource "+name, s.Block)...)
	}
	for name, s := range resp.DataSourceSchemas {
		missing = append(missing, missingDescriptions("data source "+name, s.Block)...)
	}
	sort.Strings(missing)
	for _, m := range missing {
		t.Errorf("missing description: %s", m)
	}
}

func TestProviderSchemaDescriptionsKeepHandWrittenDocs(t *testing.T) {
	server := providerserver.NewProtocol6(New("test")())()
	resp, err := server.GetProviderSchema(context.Background(), &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatalf("GetProviderSchema returned error: %v", err)
	}
	const defaults = "Defaults from Backlog when omitted."
	cases := []struct {
		block *tfprotov6.SchemaBlock
		path  []string
		want  string
	}{
		{resp.ResourceSchemas["backlog_custom_field"].Block, []string{"description"}, defaults},
		{resp.ResourceSchemas["backlog_custom_field"].Block, []string{"required"}, defaults},
		{resp.ResourceSchemas["backlog_custom_field"].Block, []string{"applicable_issue_types"}, defaults},
		{resp.ResourceSchemas["backlog_custom_field"].Block, []string{"number_min"}, defaults},
		{resp.ResourceSchemas["backlog_custom_field"].Block, []string{"number_max"}, defaults},
		{resp.ResourceSchemas["backlog_custom_field"].Block, []string{"initial_value"}, defaults},
		{resp.ResourceSchemas["backlog_custom_field"].Block, []string{"unit"}, defaults},
		{resp.ResourceSchemas["backlog_custom_field"].Block, []string{"date_min"}, defaults},
		{resp.ResourceSchemas["backlog_custom_field"].Block, []string{"date_max"}, defaults},
		{resp.ResourceSchemas["backlog_custom_field"].Block, []string{"initial_date"}, defaults},
		{resp.ResourceSchemas["backlog_custom_field"].Block, []string{"initial_shift"}, defaults},
		{resp.ResourceSchemas["backlog_custom_field"].Block, []string{"initial_value_type"}, defaults},
		{resp.ResourceSchemas["backlog_custom_field"].Block, []string{"items"}, defaults},
		{resp.ResourceSchemas["backlog_custom_field"].Block, []string{"allow_input"}, defaults},
		{resp.ResourceSchemas["backlog_custom_field"].Block, []string{"allow_add_item"}, defaults},
		{resp.ResourceSchemas["backlog_project_version"].Block, []string{"description"}, defaults},
		{resp.ResourceSchemas["backlog_project_version"].Block, []string{"start_date"}, defaults},
		{resp.ResourceSchemas["backlog_project_version"].Block, []string{"release_due_date"}, defaults},
		{resp.ResourceSchemas["backlog_project_version"].Block, []string{"archived"}, defaults},
		{resp.ResourceSchemas["backlog_project_version"].Block, []string{"observed_archived"}, "Last confirmed archive status"},
		{resp.ResourceSchemas["backlog_webhook"].Block, []string{"description"}, defaults},
		{resp.ResourceSchemas["backlog_webhook"].Block, []string{"all_event"}, defaults},
		{resp.ResourceSchemas["backlog_webhook"].Block, []string{"activity_type_ids"}, defaults},
		{resp.ResourceSchemas["backlog_webhook"].Block, []string{"activity_types"}, "Event names from the table below (Named events)"},
		{resp.ResourceSchemas["backlog_project_status_order"].Block, []string{"status_ids"}, "Every built-in and custom status ID, exactly once, in the desired order."},
		{resp.ResourceSchemas["backlog_project_status"].Block, []string{"color"}, "Use a value from the status palette below."},
		{resp.ResourceSchemas["backlog_project_status"].Block, []string{"substitute_status_id"}, "ID of another status in this project that receives issues on deletion."},
		{resp.ResourceSchemas["backlog_project"].Block, []string{"project_key"}, "Uppercase letters, digits and underscores."},
		{resp.ResourceSchemas["backlog_issue_type"].Block, []string{"substitute_issue_type_id"}, "Another issue type in the same project that receives issues on deletion."},
		{resp.DataSourceSchemas["backlog_git_repository"].Block, []string{"hook_configured"}, "Whether the repository has a Git webhook destination configured."},
		{resp.DataSourceSchemas["backlog_git_repositories"].Block, []string{"repositories", "hook_configured"}, "Whether the repository has a Git webhook destination configured."},
	}
	for _, c := range cases {
		attrs := c.block.Attributes
		var attr *tfprotov6.SchemaAttribute
		for i, name := range c.path {
			attr = nil
			for _, a := range attrs {
				if a.Name == name {
					attr = a
				}
			}
			if attr == nil {
				t.Fatalf("attribute %v not found", c.path[:i+1])
			}
			if attr.NestedType != nil {
				attrs = attr.NestedType.Attributes
			}
		}
		if !strings.Contains(attr.Description, c.want) {
			t.Errorf("%v description %q does not contain %q", c.path, attr.Description, c.want)
		}
	}
}

func missingDescriptions(path string, block *tfprotov6.SchemaBlock) []string {
	var missing []string
	if block.Description == "" {
		missing = append(missing, path)
	}
	for _, a := range block.Attributes {
		missing = append(missing, missingAttributeDescriptions(path+"."+a.Name, a)...)
	}
	for _, b := range block.BlockTypes {
		missing = append(missing, missingDescriptions(path+"."+b.TypeName, b.Block)...)
	}
	return missing
}

func missingAttributeDescriptions(path string, attr *tfprotov6.SchemaAttribute) []string {
	var missing []string
	if attr.Description == "" {
		missing = append(missing, path)
	}
	if attr.NestedType != nil {
		for _, a := range attr.NestedType.Attributes {
			missing = append(missing, missingAttributeDescriptions(path+"."+a.Name, a)...)
		}
	}
	return missing
}
