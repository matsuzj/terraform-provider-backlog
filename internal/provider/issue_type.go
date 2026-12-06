package provider

import (
	"context"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/matsuzj/terraform-provider-backlog/internal/client"
)

type issueTypeModel struct {
	ChildIdentity
	Name                  types.String `tfsdk:"name"`
	Color                 types.String `tfsdk:"color"`
	TemplateSummary       types.String `tfsdk:"template_summary"`
	TemplateDescription   types.String `tfsdk:"template_description"`
	DisplayOrder          types.Int64  `tfsdk:"display_order"`
	SubstituteIssueTypeID types.Int64  `tfsdk:"substitute_issue_type_id"`
}

func newIssueTypeResource() resource.Resource {
	return &childResource{
		name:          "issue_type",
		description:   "Manages a project issue type and the summary and description prefilled when someone creates an issue of that type. The Add API lists all roles for this operation. [Backlog API](https://developer.nulab.com/ja/docs/backlog/api/2/add-issue-type/)",
		idDescription: "Issue type ID.",
		collection:    client.IssueTypes,
		model:         func() childModel { return &issueTypeModel{} },
		attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{Required: true, MarkdownDescription: "Issue type name."},
			"color": schema.StringAttribute{Required: true, MarkdownDescription: "Choose a color from the Backlog issue type palette.", Validators: []validator.String{stringvalidator.OneOf(
				"#e30000", "#990000", "#934981", "#814fbc", "#2779ca",
				"#007e9a", "#7ea800", "#ff9200", "#ff3265", "#666665",
			)}},
			"template_summary":         schema.StringAttribute{Optional: true, Computed: true, MarkdownDescription: "Summary prefilled when someone creates an issue of this type. Omit to accept the remote value, or set to `\"\"` to clear."},
			"template_description":     schema.StringAttribute{Optional: true, Computed: true, MarkdownDescription: "Description prefilled when someone creates an issue of this type. Omit to accept the remote value, or set to `\"\"` to clear. Use `file(\"${path.module}/bug.md\")` to load a Markdown template."},
			"display_order":            schema.Int64Attribute{Computed: true, MarkdownDescription: "Integer. Issue type display order."},
			"substitute_issue_type_id": schema.Int64Attribute{Required: true, Validators: []validator.Int64{int64validator.AtLeast(1)}, Description: "Integer. Another issue type in the same project that receives issues on deletion."},
		},
	}
}

func (m *issueTypeModel) form(_ context.Context, _ bool) (url.Values, diag.Diagnostics) {
	f := url.Values{"name": {m.Name.ValueString()}, "color": {m.Color.ValueString()}}
	if !m.TemplateSummary.IsNull() && !m.TemplateSummary.IsUnknown() {
		f.Set("templateSummary", m.TemplateSummary.ValueString())
	}
	if !m.TemplateDescription.IsNull() && !m.TemplateDescription.IsUnknown() {
		f.Set("templateDescription", m.TemplateDescription.ValueString())
	}
	return f, nil
}

func (m *issueTypeModel) load(_ context.Context, obj client.ChildObject) error {
	d := childDecoder{object: obj}
	m.ID = types.Int64PointerValue(childValue[int64](&d, "id", true))
	m.Name = types.StringPointerValue(childValue[string](&d, "name", true))
	m.Color = types.StringPointerValue(childValue[string](&d, "color", true))
	m.DisplayOrder = types.Int64PointerValue(childValue[int64](&d, "displayOrder", false))
	m.TemplateSummary = templateText(&d, "templateSummary")
	m.TemplateDescription = templateText(&d, "templateDescription")
	return d.err
}

// Backlog may represent an unset template as null. Use the same empty string
// in state that a configuration uses to clear it.
func templateText(d *childDecoder, key string) types.String {
	value := childValue[string](d, key, false)
	if value == nil {
		return types.StringValue("")
	}
	return types.StringValue(*value)
}
