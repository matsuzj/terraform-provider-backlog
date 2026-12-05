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

type statusModel struct {
	ChildIdentity
	Name               types.String `tfsdk:"name"`
	Color              types.String `tfsdk:"color"`
	DisplayOrder       types.Int64  `tfsdk:"display_order"`
	SubstituteStatusID types.Int64  `tfsdk:"substitute_status_id"`
}

func newStatusResource() resource.Resource {
	return &childResource{
		name:       "project_status",
		collection: client.Statuses,
		model:      func() childModel { return &statusModel{} },
		attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{Required: true},
			"color": schema.StringAttribute{Required: true, Validators: []validator.String{stringvalidator.OneOf(
				"#ea2c00", "#e87758", "#e07b9a", "#868cb7", "#3b9dbd",
				"#4caf93", "#b0be3c", "#eda62a", "#f42858", "#393939",
			)}},
			"display_order":        schema.Int64Attribute{Computed: true},
			"substitute_status_id": schema.Int64Attribute{Required: true, Validators: []validator.Int64{int64validator.AtLeast(1)}, Description: "ID of the status assigned to existing issues when this custom status is deleted."},
		},
	}
}

func (m *statusModel) form(_ context.Context, _ bool) (url.Values, diag.Diagnostics) {
	f := url.Values{"name": {m.Name.ValueString()}, "color": {m.Color.ValueString()}}
	return f, nil
}

func (m *statusModel) load(_ context.Context, obj client.ChildObject) error {
	d := childDecoder{object: obj}
	m.ID = types.Int64PointerValue(childValue[int64](&d, "id", true))
	m.Name = types.StringPointerValue(childValue[string](&d, "name", true))
	m.Color = types.StringPointerValue(childValue[string](&d, "color", true))
	m.DisplayOrder = types.Int64PointerValue(childValue[int64](&d, "displayOrder", false))
	return d.err
}
