package provider

import (
	"context"
	"fmt"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/matsuzj/terraform-provider-backlog/internal/client"
)

type versionModel struct {
	ChildIdentity
	Name             types.String `tfsdk:"name"`
	Description      types.String `tfsdk:"description"`
	StartDate        types.String `tfsdk:"start_date"`
	ReleaseDueDate   types.String `tfsdk:"release_due_date"`
	Archived         types.Bool   `tfsdk:"archived"`
	ObservedArchived types.Bool   `tfsdk:"observed_archived"`
	DisplayOrder     types.Int64  `tfsdk:"display_order"`
}

func newVersionResource() resource.Resource {
	return &childResource{
		name:       "project_version",
		collection: client.Versions,
		model:      func() childModel { return &versionModel{} },
		attributes: map[string]schema.Attribute{
			"name":              schema.StringAttribute{Required: true},
			"description":       schema.StringAttribute{Optional: true, Computed: true},
			"start_date":        schema.StringAttribute{Optional: true, Computed: true},
			"release_due_date":  schema.StringAttribute{Optional: true, Computed: true},
			"observed_archived": schema.BoolAttribute{Computed: true, Description: "Archive status last confirmed by Backlog. Unknown outcome after a failed archive request is represented by null until refresh."},
			"archived":          schema.BoolAttribute{Optional: true, Computed: true},
			"display_order":     schema.Int64Attribute{Computed: true},
		},
	}
}

func (m *versionModel) form(ctx context.Context, create bool) (url.Values, diag.Diagnostics) {
	f := url.Values{}
	var d diag.Diagnostics

	if !m.Name.IsUnknown() && !m.Name.IsNull() {
		f.Set("name", m.Name.ValueString())
	}
	if !m.Description.IsUnknown() && !m.Description.IsNull() {
		f.Set("description", m.Description.ValueString())
	}
	if !m.StartDate.IsUnknown() && !m.StartDate.IsNull() {
		f.Set("startDate", m.StartDate.ValueString())
	}
	if !m.ReleaseDueDate.IsUnknown() && !m.ReleaseDueDate.IsNull() {
		f.Set("releaseDueDate", m.ReleaseDueDate.ValueString())
	}
	if !m.Archived.IsUnknown() && !m.Archived.IsNull() && !create {
		f.Set("archived", fmt.Sprint(m.Archived.ValueBool()))
	}
	return f, d
}

func (m *versionModel) load(ctx context.Context, obj client.ChildObject) error {
	d := childDecoder{object: obj}
	m.ID = types.Int64PointerValue(childValue[int64](&d, "id", true))
	m.Name = types.StringPointerValue(childValue[string](&d, "name", true))
	m.Description = types.StringPointerValue(childValue[string](&d, "description", false))
	m.StartDate = d.date("startDate")
	m.ReleaseDueDate = d.date("releaseDueDate")
	m.Archived = types.BoolPointerValue(childValue[bool](&d, "archived", false))
	m.ObservedArchived = m.Archived
	m.DisplayOrder = types.Int64PointerValue(childValue[int64](&d, "displayOrder", false))
	return d.err
}
