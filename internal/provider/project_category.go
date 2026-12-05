package provider

import (
	"context"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/matsuzj/terraform-provider-backlog/internal/client"
)

type categoryModel struct {
	ChildIdentity
	Name         types.String `tfsdk:"name"`
	DisplayOrder types.Int64  `tfsdk:"display_order"`
}

func newCategoryResource() resource.Resource {
	return &childResource{
		name:       "project_category",
		collection: client.Categories,
		model:      func() childModel { return &categoryModel{} },
		attributes: map[string]schema.Attribute{
			"name":          schema.StringAttribute{Required: true},
			"display_order": schema.Int64Attribute{Computed: true},
		},
	}
}

func (m *categoryModel) form(ctx context.Context, create bool) (url.Values, diag.Diagnostics) {
	f := url.Values{}
	var d diag.Diagnostics

	if !m.Name.IsUnknown() && !m.Name.IsNull() {
		f.Set("name", m.Name.ValueString())
	}
	return f, d
}

func (m *categoryModel) load(ctx context.Context, obj client.ChildObject) error {
	d := childDecoder{object: obj}
	m.ID = types.Int64PointerValue(childValue[int64](&d, "id", true))
	m.Name = types.StringPointerValue(childValue[string](&d, "name", true))
	m.DisplayOrder = types.Int64PointerValue(childValue[int64](&d, "displayOrder", false))
	return d.err
}
