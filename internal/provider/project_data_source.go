package provider

import (
	"context"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"

	"github.com/matsuzj/terraform-provider-backlog/internal/client"
)

var (
	_ datasource.DataSource              = &projectDataSource{}
	_ datasource.DataSourceWithConfigure = &projectDataSource{}
)

type projectDataSource struct{ client *client.Client }

func NewProjectDataSource() datasource.DataSource { return &projectDataSource{} }

func (d *projectDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_project"
}

func (d *projectDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Reads an existing Backlog project by numeric ID or project key. Configure exactly one selector.",
		Attributes: map[string]schema.Attribute{
			"id":                                     schema.Int64Attribute{Optional: true, Computed: true, MarkdownDescription: "Numeric project ID. Use this or project_key as the selector."},
			"project_key":                            schema.StringAttribute{Optional: true, Computed: true, Validators: projectKeyValidators(), MarkdownDescription: "Project key. Use this or id as the selector."},
			"name":                                   schema.StringAttribute{Computed: true, MarkdownDescription: "Project name."},
			"chart_enabled":                          schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether charts are enabled."},
			"use_resolved_for_chart":                 schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether Resolved and later statuses are treated as Closed in charts."},
			"subtasking_enabled":                     schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether parent-child issues are enabled."},
			"grandchild_issue_enabled":               schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether third-level subtasks are enabled. Effective only when subtasking_enabled is true."},
			"project_leader_can_edit_project_leader": schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether project administrators can manage each other."},
			"use_wiki":                               schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether Wiki is enabled."},
			"use_document":                           schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether Documents are enabled."},
			"use_file_sharing":                       schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether shared files are enabled."},
			"use_wiki_tree_view":                     schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether Wiki tree view is enabled."},
			"use_subversion":                         schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether Subversion is enabled."},
			"use_git":                                schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether Git is enabled."},
			"use_original_image_size_at_wiki":        schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether Wiki images are displayed at their original size."},
			"text_formatting_rule":                   schema.StringAttribute{Computed: true, MarkdownDescription: "`backlog` or `markdown`."},
			"archived":                               schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether the project is archived. Backlog applies this after creation."},
			"display_order":                          schema.Int64Attribute{Computed: true, MarkdownDescription: "Display order assigned by Backlog."},
			"use_dev_attributes":                     schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether priorities, versions, and milestones are enabled."},
		},
	}
}

func (d *projectDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	resp.Diagnostics.Append(configureClient(req.ProviderData, &d.client)...)
}

func (d *projectDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	if d.client == nil {
		resp.Diagnostics.AddError("Unconfigured Backlog client", "The provider has not been configured.")
		return
	}
	var config projectModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	idConfigured := !config.ID.IsNull() && !config.ID.IsUnknown()
	keyConfigured := !config.ProjectKey.IsNull() && !config.ProjectKey.IsUnknown()
	if idConfigured == keyConfigured {
		resp.Diagnostics.AddError("Invalid Backlog project selector", "Configure exactly one of id or project_key.")
		return
	}
	selector := config.ProjectKey.ValueString()
	if idConfigured {
		if config.ID.ValueInt64() <= 0 {
			resp.Diagnostics.AddError("Invalid Backlog project ID", "id must be a positive integer.")
			return
		}
		selector = strconv.FormatInt(config.ID.ValueInt64(), 10)
	}
	project, err := d.client.GetProject(ctx, selector)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read Backlog project", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, flattenProject(project))...)
}
