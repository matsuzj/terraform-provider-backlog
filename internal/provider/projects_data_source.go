package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/matsuzj/terraform-provider-backlog/internal/client"
)

type projectsDataSource struct{ client *client.Client }

func newProjectsDataSource() datasource.DataSource { return &projectsDataSource{} }

func (d *projectsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_projects"
}

func (d *projectsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "Lists the Backlog projects visible to the provider credential. Match the project key to its numeric ID when preparing an import or setting `project_id` on a child resource.", Attributes: map[string]schema.Attribute{
		"archived": schema.BoolAttribute{Optional: true, Description: "Filter by archive status. Omit to include both."},
		"all":      schema.BoolAttribute{Optional: true, Description: "As a space administrator, include projects you have not joined."},
		"projects": schema.ListNestedAttribute{Computed: true, MarkdownDescription: "Each object has numeric `id`, string `project_key`, string `name` and boolean `archived`. An empty result is an empty list.", NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
			"id":          schema.Int64Attribute{Computed: true, MarkdownDescription: "Numeric project ID."},
			"project_key": schema.StringAttribute{Computed: true, MarkdownDescription: "Project key."},
			"name":        schema.StringAttribute{Computed: true, MarkdownDescription: "Project name."},
			"archived":    schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether the project is archived."},
		}}},
	}}
}
func (d *projectsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	resp.Diagnostics.Append(configureClient(req.ProviderData, &d.client)...)
}

func (d *projectsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var archived, all types.Bool
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("archived"), &archived)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("all"), &all)...)
	if resp.Diagnostics.HasError() {
		return
	}
	projects, err := d.client.ListProjects(ctx, archived.ValueBoolPointer(), all.ValueBoolPointer())
	if err != nil {
		resp.Diagnostics.AddError("Could not list projects", err.Error())
		return
	}
	type entry struct {
		ID       int64  `tfsdk:"id"`
		Key      string `tfsdk:"project_key"`
		Name     string `tfsdk:"name"`
		Archived bool   `tfsdk:"archived"`
	}
	items := make([]entry, len(projects))
	for i, p := range projects {
		items[i] = entry{p.ID, p.ProjectKey, p.Name, p.Archived}
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("archived"), archived)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("all"), all)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("projects"), items)...)
}
