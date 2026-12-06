package provider

import (
	"context"
	"fmt"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/matsuzj/terraform-provider-backlog/internal/client"
)

type customFieldModel struct {
	ChildIdentity
	TypeID               types.Int64   `tfsdk:"type_id"`
	Name                 types.String  `tfsdk:"name"`
	Description          types.String  `tfsdk:"description"`
	Required             types.Bool    `tfsdk:"required"`
	ApplicableIssueTypes types.Set     `tfsdk:"applicable_issue_types"`
	NumberMin            types.Float64 `tfsdk:"number_min"`
	NumberMax            types.Float64 `tfsdk:"number_max"`
	InitialValue         types.Float64 `tfsdk:"initial_value"`
	Unit                 types.String  `tfsdk:"unit"`
	DateMin              types.String  `tfsdk:"date_min"`
	DateMax              types.String  `tfsdk:"date_max"`
	InitialDate          types.String  `tfsdk:"initial_date"`
	InitialShift         types.Int64   `tfsdk:"initial_shift"`
	InitialValueType     types.Int64   `tfsdk:"initial_value_type"`
	Items                types.List    `tfsdk:"items"`
	AllowInput           types.Bool    `tfsdk:"allow_input"`
	AllowAddItem         types.Bool    `tfsdk:"allow_add_item"`
}

func newCustomFieldResource() resource.Resource {
	return &customFieldResource{childResource: childResource{
		name:          "custom_field",
		description:   "An issue custom field definition belongs to the project identified by `project_id`. Changing the project replaces the resource. A space or project administrator can create a field. [Backlog API](https://developer.nulab.com/ja/docs/backlog/api/2/add-custom-field/)",
		idDescription: "Numeric custom field ID.",
		collection:    client.CustomFields,
		model:         func() childModel { return &customFieldModel{} },
		attributes: map[string]schema.Attribute{
			"type_id":                fieldTypeID(),
			"name":                   schema.StringAttribute{Required: true, MarkdownDescription: "Custom field name."},
			"description":            schema.StringAttribute{Optional: true, Computed: true, MarkdownDescription: "Custom field description. Defaults from Backlog when omitted."},
			"required":               schema.BoolAttribute{Optional: true, Computed: true, MarkdownDescription: "Whether the custom field is required. Defaults from Backlog when omitted."},
			"applicable_issue_types": schema.SetAttribute{Optional: true, Computed: true, ElementType: types.Int64Type, MarkdownDescription: "Set of integers. Numeric issue type IDs. Set to `[]` to request clearing the collection. Omit the attribute to accept the value supplied by Backlog. Defaults from Backlog when omitted."},
			"number_min":             schema.Float64Attribute{Optional: true, Computed: true, MarkdownDescription: "Minimum value. Number fields only. Defaults from Backlog when omitted."},
			"number_max":             schema.Float64Attribute{Optional: true, Computed: true, MarkdownDescription: "Maximum value. Number fields only. Defaults from Backlog when omitted."},
			"initial_value":          schema.Float64Attribute{Optional: true, Computed: true, MarkdownDescription: "Initial value. Number fields only. Defaults from Backlog when omitted."},
			"unit":                   schema.StringAttribute{Optional: true, Computed: true, MarkdownDescription: "Unit. Number fields only. Defaults from Backlog when omitted."},
			"date_min":               schema.StringAttribute{Optional: true, Computed: true, MarkdownDescription: "Minimum date. Date fields only. Defaults from Backlog when omitted."},
			"date_max":               schema.StringAttribute{Optional: true, Computed: true, MarkdownDescription: "Maximum date. Date fields only. Defaults from Backlog when omitted."},
			"initial_date":           schema.StringAttribute{Optional: true, Computed: true, MarkdownDescription: "Initial date. Date fields only. Defaults from Backlog when omitted."},
			"initial_shift":          schema.Int64Attribute{Optional: true, Computed: true, MarkdownDescription: "Integer. Initial shift. Date fields only. Defaults from Backlog when omitted."},
			"initial_value_type":     schema.Int64Attribute{Optional: true, Computed: true, MarkdownDescription: "Integer. Initial value type. Date fields only. Defaults from Backlog when omitted."},
			"items":                  schema.ListAttribute{Optional: true, Computed: true, ElementType: types.StringType, MarkdownDescription: "Ordered item names. List fields only. Set to `[]` to request clearing the collection. Omit the attribute to accept the value supplied by Backlog. Defaults from Backlog when omitted."},
			"allow_input":            schema.BoolAttribute{Optional: true, Computed: true, MarkdownDescription: "Allow input. List fields only. Defaults from Backlog when omitted."},
			"allow_add_item":         schema.BoolAttribute{Optional: true, Computed: true, MarkdownDescription: "Allow adding items. List fields only. Defaults from Backlog when omitted."},
		},
	}}
}

type customFieldResource struct{ childResource }

// Validate the type-specific options during planning, including before a
// type change that would replace the existing field.
func (r *customFieldResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var m customFieldModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() || m.TypeID.IsUnknown() || m.TypeID.IsNull() {
		return
	}
	kind := m.TypeID.ValueInt64()
	groups := []struct {
		valid  bool
		family string
		values []attr.Value
	}{
		{kind == 3, "number", []attr.Value{m.NumberMin, m.NumberMax, m.Unit, m.InitialValue}},
		{kind == 4, "date", []attr.Value{m.DateMin, m.DateMax, m.InitialDate, m.InitialShift, m.InitialValueType}},
		{kind >= 5 && kind <= 8, "list", []attr.Value{m.Items, m.AllowInput, m.AllowAddItem}},
	}
	for _, group := range groups {
		if group.valid {
			continue
		}
		for _, v := range group.values {
			if !v.IsNull() && !v.IsUnknown() {
				resp.Diagnostics.AddError("Invalid custom field configuration", fmt.Sprintf("The %s options cannot be used with type_id %d.", group.family, kind))
				break
			}
		}
	}
}

func (m *customFieldModel) form(ctx context.Context, create bool) (url.Values, diag.Diagnostics) {
	f := url.Values{}
	var d diag.Diagnostics
	fieldType := m.TypeID.ValueInt64()
	if !m.TypeID.IsUnknown() && !m.TypeID.IsNull() && create {
		f.Set("typeId", fmt.Sprint(m.TypeID.ValueInt64()))
	}
	if !m.Name.IsUnknown() && !m.Name.IsNull() {
		f.Set("name", m.Name.ValueString())
	}
	if !m.Description.IsUnknown() && !m.Description.IsNull() {
		f.Set("description", m.Description.ValueString())
	}
	if !m.Required.IsUnknown() && !m.Required.IsNull() {
		f.Set("required", fmt.Sprint(m.Required.ValueBool()))
	}
	if !m.ApplicableIssueTypes.IsUnknown() && !m.ApplicableIssueTypes.IsNull() {
		var values []int64
		d.Append(m.ApplicableIssueTypes.ElementsAs(ctx, &values, false)...)
		if len(values) == 0 {
			f.Set("applicableIssueTypes[]", "")
		}
		for _, item := range values {
			f.Add("applicableIssueTypes[]", fmt.Sprint(item))
		}
	}
	if !m.NumberMin.IsUnknown() && !m.NumberMin.IsNull() {
		if fieldType != 3 {
			d.AddError("Invalid custom field option", "number_min is incompatible with type_id")
			return nil, d
		}
		f.Set("min", fmt.Sprint(m.NumberMin.ValueFloat64()))
	}
	if !m.NumberMax.IsUnknown() && !m.NumberMax.IsNull() {
		if fieldType != 3 {
			d.AddError("Invalid custom field option", "number_max is incompatible with type_id")
			return nil, d
		}
		f.Set("max", fmt.Sprint(m.NumberMax.ValueFloat64()))
	}
	if !m.InitialValue.IsUnknown() && !m.InitialValue.IsNull() {
		if fieldType != 3 {
			d.AddError("Invalid custom field option", "initial_value is incompatible with type_id")
			return nil, d
		}
		f.Set("initialValue", fmt.Sprint(m.InitialValue.ValueFloat64()))
	}
	if !m.Unit.IsUnknown() && !m.Unit.IsNull() {
		if fieldType != 3 {
			d.AddError("Invalid custom field option", "unit is incompatible with type_id")
			return nil, d
		}
		f.Set("unit", m.Unit.ValueString())
	}
	if !m.DateMin.IsUnknown() && !m.DateMin.IsNull() {
		if fieldType != 4 {
			d.AddError("Invalid custom field option", "date_min is incompatible with type_id")
			return nil, d
		}
		f.Set("min", m.DateMin.ValueString())
	}
	if !m.DateMax.IsUnknown() && !m.DateMax.IsNull() {
		if fieldType != 4 {
			d.AddError("Invalid custom field option", "date_max is incompatible with type_id")
			return nil, d
		}
		f.Set("max", m.DateMax.ValueString())
	}
	if !m.InitialDate.IsUnknown() && !m.InitialDate.IsNull() {
		if fieldType != 4 {
			d.AddError("Invalid custom field option", "initial_date is incompatible with type_id")
			return nil, d
		}
		f.Set("initialDate", m.InitialDate.ValueString())
	}
	if !m.InitialShift.IsUnknown() && !m.InitialShift.IsNull() {
		if fieldType != 4 {
			d.AddError("Invalid custom field option", "initial_shift is incompatible with type_id")
			return nil, d
		}
		f.Set("initialShift", fmt.Sprint(m.InitialShift.ValueInt64()))
	}
	if !m.InitialValueType.IsUnknown() && !m.InitialValueType.IsNull() {
		if fieldType != 4 {
			d.AddError("Invalid custom field option", "initial_value_type is incompatible with type_id")
			return nil, d
		}
		f.Set("initialValueType", fmt.Sprint(m.InitialValueType.ValueInt64()))
	}
	if !m.Items.IsUnknown() && !m.Items.IsNull() {
		if fieldType < 5 {
			d.AddError("Invalid custom field option", "items is incompatible with type_id")
			return nil, d
		}
		var values []string
		d.Append(m.Items.ElementsAs(ctx, &values, false)...)
		if len(values) == 0 {
			f.Set("items[]", "")
		}
		for _, item := range values {
			f.Add("items[]", fmt.Sprint(item))
		}
	}
	if !m.AllowInput.IsUnknown() && !m.AllowInput.IsNull() {
		if fieldType < 5 {
			d.AddError("Invalid custom field option", "allow_input is incompatible with type_id")
			return nil, d
		}
		f.Set("allowInput", fmt.Sprint(m.AllowInput.ValueBool()))
	}
	if !m.AllowAddItem.IsUnknown() && !m.AllowAddItem.IsNull() {
		if fieldType < 5 {
			d.AddError("Invalid custom field option", "allow_add_item is incompatible with type_id")
			return nil, d
		}
		f.Set("allowAddItem", fmt.Sprint(m.AllowAddItem.ValueBool()))
	}
	return f, d
}

func (m *customFieldModel) load(ctx context.Context, obj client.ChildObject) error {
	// Inactive type-specific attributes must become typed nulls after apply.
	*m = customFieldModel{ChildIdentity: m.ChildIdentity, Items: types.ListNull(types.StringType)}
	d := childDecoder{object: obj}
	m.ID = types.Int64PointerValue(childValue[int64](&d, "id", true))
	m.TypeID = types.Int64PointerValue(childValue[int64](&d, "typeId", true))
	m.Name = types.StringPointerValue(childValue[string](&d, "name", true))
	m.Description = types.StringPointerValue(childValue[string](&d, "description", false))
	m.Required = types.BoolPointerValue(childValue[bool](&d, "required", false))
	m.ApplicableIssueTypes = d.ids(ctx, "applicableIssueTypes")
	switch m.TypeID.ValueInt64() {
	case 3:
		m.NumberMin = types.Float64PointerValue(childValue[float64](&d, "min", false))
		m.NumberMax = types.Float64PointerValue(childValue[float64](&d, "max", false))
		m.InitialValue = types.Float64PointerValue(childValue[float64](&d, "initialValue", false))
		m.Unit = types.StringPointerValue(childValue[string](&d, "unit", false))
	case 4:
		m.DateMin = d.date("min")
		m.DateMax = d.date("max")
		m.InitialDate = d.date("initialDate")
		m.InitialShift = types.Int64PointerValue(childValue[int64](&d, "initialShift", false))
		m.InitialValueType = types.Int64PointerValue(childValue[int64](&d, "initialValueType", false))
	case 5, 6, 7, 8:
		m.Items = d.itemNames(ctx)
		m.AllowInput = types.BoolPointerValue(childValue[bool](&d, "allowInput", false))
		m.AllowAddItem = types.BoolPointerValue(childValue[bool](&d, "allowAddItem", false))
	}
	return d.err
}
