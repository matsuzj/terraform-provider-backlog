package provider

import (
	"context"
	"fmt"
	"maps"
	"net/url"
	"slices"

	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/matsuzj/terraform-provider-backlog/internal/client"
)

type webhookModel struct {
	ChildIdentity
	Name            types.String `tfsdk:"name"`
	HookURL         types.String `tfsdk:"hook_url"`
	Description     types.String `tfsdk:"description"`
	AllEvent        types.Bool   `tfsdk:"all_event"`
	ActivityTypes   types.Set    `tfsdk:"activity_types"`
	ActivityTypeIDs types.Set    `tfsdk:"activity_type_ids"`
}

func newWebhookResource() resource.Resource {
	return &childResource{
		name:          "webhook",
		description:   "A project webhook belongs to the project identified by `project_id`. Changing the project replaces the resource. A space or project administrator can create a webhook. [Backlog API](https://developer.nulab.com/ja/docs/backlog/api/2/add-webhook/)",
		idDescription: "Numeric webhook ID.",
		collection:    client.Webhooks,
		model:         func() childModel { return &webhookModel{} },
		attributes: map[string]schema.Attribute{
			"name":        schema.StringAttribute{Required: true, MarkdownDescription: "Webhook name."},
			"hook_url":    schema.StringAttribute{Required: true, Sensitive: true, MarkdownDescription: "Webhook URL. hook_url is sensitive and is stored in Terraform state. Protect the state backend."},
			"description": schema.StringAttribute{Optional: true, Computed: true, MarkdownDescription: "Webhook description. Defaults from Backlog when omitted."},
			"all_event":   schema.BoolAttribute{Optional: true, Computed: true, MarkdownDescription: "Use `all_event` for every event. For selected events, configure either `activity_types` or `activity_type_ids`. Defaults from Backlog when omitted."},
			"activity_types": schema.SetAttribute{
				Optional: true, Computed: true, ElementType: types.StringType,
				MarkdownDescription: "Event names from the table below (Named events), for example `[\"git_push\", \"pull_request_created\"]`. Set `activity_types` to `[]` to request clearing the selection. Refresh and import return both representations when all IDs have known names. For an unrecognized ID, the full numeric set remains available and the names attribute is null.",
				Validators: []validator.Set{
					setvalidator.ConflictsWith(path.MatchRoot("activity_type_ids")),
					setvalidator.ValueStringsAre(stringvalidator.OneOf(slices.Sorted(maps.Keys(activityTypeIDs))...)),
				},
			},
			"activity_type_ids": schema.SetAttribute{Optional: true, Computed: true, ElementType: types.Int64Type, MarkdownDescription: "Set of integers. Numeric activity type IDs. Set `activity_type_ids` to `[]` to request clearing the collection. Omit the attribute to accept the value supplied by Backlog. Defaults from Backlog when omitted."},
		},
	}
}

func (m *webhookModel) form(ctx context.Context, create bool) (url.Values, diag.Diagnostics) {
	f := url.Values{}
	var d diag.Diagnostics

	if !m.Name.IsUnknown() && !m.Name.IsNull() {
		f.Set("name", m.Name.ValueString())
	}
	if !m.HookURL.IsUnknown() && !m.HookURL.IsNull() {
		f.Set("hookUrl", m.HookURL.ValueString())
	}
	if !m.Description.IsUnknown() && !m.Description.IsNull() {
		f.Set("description", m.Description.ValueString())
	}
	if !m.AllEvent.IsUnknown() && !m.AllEvent.IsNull() {
		f.Set("allEvent", fmt.Sprint(m.AllEvent.ValueBool()))
	}
	var ids []int64
	switch {
	case !m.ActivityTypes.IsUnknown() && !m.ActivityTypes.IsNull():
		var names []string
		d.Append(m.ActivityTypes.ElementsAs(ctx, &names, false)...)
		for _, name := range names {
			id, ok := activityTypeIDs[name]
			if !ok {
				d.AddError("Unknown webhook activity type", name)
				return nil, d
			}
			ids = append(ids, id)
		}
	case !m.ActivityTypeIDs.IsUnknown() && !m.ActivityTypeIDs.IsNull():
		d.Append(m.ActivityTypeIDs.ElementsAs(ctx, &ids, false)...)
	default:
		return f, d
	}
	if len(ids) == 0 {
		f.Set("activityTypeIds[]", "")
	}
	for _, id := range ids {
		f.Add("activityTypeIds[]", fmt.Sprint(id))
	}
	return f, d
}

func (m *webhookModel) load(ctx context.Context, obj client.ChildObject) error {
	d := childDecoder{object: obj}
	m.ID = types.Int64PointerValue(childValue[int64](&d, "id", true))
	m.Name = types.StringPointerValue(childValue[string](&d, "name", true))
	m.HookURL = types.StringPointerValue(childValue[string](&d, "hookUrl", true))
	m.Description = types.StringPointerValue(childValue[string](&d, "description", false))
	m.AllEvent = types.BoolPointerValue(childValue[bool](&d, "allEvent", false))
	ids := childValue[[]int64](&d, "activityTypeIds", false)
	m.ActivityTypeIDs = types.SetNull(types.Int64Type)
	m.ActivityTypes = types.SetNull(types.StringType)
	if ids == nil {
		return d.err
	}
	set, diags := types.SetValueFrom(ctx, types.Int64Type, *ids)
	if diags.HasError() {
		return fmt.Errorf("invalid webhook activity IDs: %v", diags)
	}
	m.ActivityTypeIDs = set
	names := make([]string, 0, len(*ids))
	for _, id := range *ids {
		name, ok := activityTypeNames[id]
		if !ok {
			return nil
		} // Preserve new event IDs even when this provider has no name for them.
		names = append(names, name)
	}
	set, diags = types.SetValueFrom(ctx, types.StringType, names)
	if diags.HasError() {
		return fmt.Errorf("invalid webhook activity names: %v", diags)
	}
	m.ActivityTypes = set
	return d.err
}
