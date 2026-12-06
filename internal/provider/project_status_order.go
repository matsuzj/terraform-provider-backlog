package provider

import (
	"context"
	"errors"
	"slices"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/matsuzj/terraform-provider-backlog/internal/client"
)

type statusOrderResource struct{ client *client.Client }

func newStatusOrderResource() resource.Resource { return &statusOrderResource{} }

func (r *statusOrderResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_project_status_order"
}

func (r *statusOrderResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "Sets the display order of all issue statuses in one project. Define one order resource per project. Updating the order requires a space administrator. [Backlog API](https://developer.nulab.com/ja/docs/backlog/api/2/update-order-of-status/)", Attributes: map[string]schema.Attribute{
		"project_id": immutableID("Numeric project ID."),
		"status_ids": schema.ListAttribute{Required: true, ElementType: types.Int64Type, Description: "List of integers. Every built-in and custom status ID, exactly once, in the desired order.", Validators: []validator.List{listvalidator.SizeAtLeast(4), listvalidator.UniqueValues(), listvalidator.ValueInt64sAre(int64validator.AtLeast(1))}},
	}}
}

func (r *statusOrderResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	resp.Diagnostics.Append(configureClient(req.ProviderData, &r.client)...)
}

type statusOrderModel struct {
	ProjectID types.Int64 `tfsdk:"project_id"`
	StatusIDs types.List  `tfsdk:"status_ids"`
}

func (r *statusOrderResource) apply(ctx context.Context, plan tfsdk.Plan, state *tfsdk.State, d *diag.Diagnostics) {
	var model statusOrderModel
	d.Append(plan.Get(ctx, &model)...)
	if d.HasError() {
		return
	}
	var ids []int64
	d.Append(model.StatusIDs.ElementsAs(ctx, &ids, false)...)
	if d.HasError() {
		return
	}
	actual, err := r.client.StatusOrder(ctx, model.ProjectID.ValueInt64(), ids)
	if err != nil {
		d.AddError("Could not set project status order", err.Error())
		return
	}
	if !slices.Equal(actual, ids) {
		d.AddError("Backlog returned a different status order", "Refresh the project status order and check the complete list of status IDs.")
		return
	}
	d.Append(state.Set(ctx, model)...)
}

func (r *statusOrderResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	r.apply(ctx, req.Plan, &resp.State, &resp.Diagnostics)
}

func (r *statusOrderResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	r.apply(ctx, req.Plan, &resp.State, &resp.Diagnostics)
}

func (r *statusOrderResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var model statusOrderModel
	resp.Diagnostics.Append(req.State.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ids, err := r.client.StatusOrder(ctx, model.ProjectID.ValueInt64(), nil)
	if errors.Is(err, client.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Could not read project status order", err.Error())
		return
	}
	value, diags := types.ListValueFrom(ctx, types.Int64Type, ids)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	model.StatusIDs = value
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

// The display order belongs to the project. Destroy releases management.
func (r *statusOrderResource) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {
}

func (r *statusOrderResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil || id <= 0 {
		resp.Diagnostics.AddError("Invalid project ID", "Import the status order using a positive numeric project ID.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("project_id"), id)...)
}
