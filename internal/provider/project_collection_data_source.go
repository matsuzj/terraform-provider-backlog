package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/matsuzj/terraform-provider-backlog/internal/client"
)

// Each collection exposes just the names and numeric IDs used for lookup and import.
type projectCollectionDataSource struct {
	name        string
	description string
	collection  client.ProjectCollection
	client      *client.Client
}

func collectionDataSource(name, description string, collection client.ProjectCollection) func() datasource.DataSource {
	return func() datasource.DataSource {
		return &projectCollectionDataSource{name: name, description: description, collection: collection}
	}
}

func (d *projectCollectionDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_project_" + d.name
}

func (d *projectCollectionDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: d.description, Attributes: map[string]schema.Attribute{
		"project_id": schema.Int64Attribute{Required: true, Validators: []validator.Int64{int64validator.AtLeast(1)}, MarkdownDescription: "Positive numeric ID of the Backlog project."},
		"items": schema.ListNestedAttribute{Computed: true, MarkdownDescription: "Matching entries. Each entry contains the following attributes.", NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
			"id":   schema.Int64Attribute{Computed: true, MarkdownDescription: "The Backlog ID of the entry."},
			"name": schema.StringAttribute{Computed: true, MarkdownDescription: "The display name of the entry."},
		}}},
	}}
}

func (d *projectCollectionDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	resp.Diagnostics.Append(configureClient(req.ProviderData, &d.client)...)
}

func (d *projectCollectionDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var project int64
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("project_id"), &project)...)
	if resp.Diagnostics.HasError() {
		return
	}
	objects, err := d.client.ListChildren(ctx, d.collection, project)
	if err != nil {
		resp.Diagnostics.AddError("Could not list project "+d.name, err.Error())
		return
	}
	type item struct {
		ID   int64  `tfsdk:"id"`
		Name string `tfsdk:"name"`
	}
	items := make([]item, 0, len(objects))
	for _, obj := range objects {
		id, err := obj.ID()
		if err != nil {
			resp.Diagnostics.AddError("Invalid project "+d.name, err.Error())
			return
		}
		decoder := childDecoder{object: obj}
		name := childValue[string](&decoder, "name", true)
		if decoder.err != nil {
			resp.Diagnostics.AddError("Invalid project "+d.name, decoder.err.Error())
			return
		}
		items = append(items, item{id, *name})
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("project_id"), project)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("items"), items)...)
}
