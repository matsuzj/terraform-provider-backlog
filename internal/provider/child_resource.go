package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/matsuzj/terraform-provider-backlog/internal/client"
)

type ChildIdentity struct {
	ProjectID types.Int64 `tfsdk:"project_id"`
	ID        types.Int64 `tfsdk:"id"`
}

func (i ChildIdentity) identity() ChildIdentity { return i }

type childModel interface {
	identity() ChildIdentity
	form(context.Context, bool) (url.Values, diag.Diagnostics)
	load(context.Context, client.ChildObject) error
}

type childResource struct {
	name          string
	description   string
	idDescription string
	collection    client.ProjectCollection
	attributes    map[string]schema.Attribute
	model         func() childModel
	client        *client.Client
}

func (r *childResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + r.name
}
func (r *childResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	attrs := map[string]schema.Attribute{
		"project_id": immutableID("Numeric project ID."),
		"id":         schema.Int64Attribute{Computed: true, PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()}, MarkdownDescription: "Integer. " + r.idDescription},
	}
	for k, v := range r.attributes {
		attrs[k] = v
	}
	resp.Schema = schema.Schema{MarkdownDescription: r.description, Attributes: attrs}
}
func immutableID(description string) schema.Int64Attribute {
	return schema.Int64Attribute{Required: true, Validators: []validator.Int64{int64validator.AtLeast(1)}, PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()}, MarkdownDescription: "Integer. " + description}
}

func fieldTypeID() schema.Int64Attribute {
	a := immutableID("Field type. Backlog field types are text (1), sentence (2), number (3), date (4), single list (5), multiple list (6), checkbox (7), and radio (8). Changing type replaces the field.")
	a.Validators = []validator.Int64{int64validator.Between(1, 8)}
	return a
}

func (r *childResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	resp.Diagnostics.Append(configureClient(req.ProviderData, &r.client)...)
}
func (r *childResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	m := r.model()
	resp.Diagnostics.Append(req.Plan.Get(ctx, m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(r.write(ctx, m, m, 0)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, m)...)
	// Backlog accepts archived only on Update Version.
	if v, ok := m.(*versionModel); ok {
		var archived types.Bool
		resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("archived"), &archived)...)
		if archived.ValueBool() && !v.Archived.ValueBool() {
			obj, err := r.client.WriteChild(ctx, r.collection, v.ProjectID.ValueInt64(), v.ID.ValueInt64(), url.Values{"name": {v.Name.ValueString()}, "archived": {"true"}})
			if err == nil {
				// Decode into a copy: an incomplete PATCH response must not
				// overwrite the identity from the successful POST.
				updated := *v
				err = updated.load(ctx, obj)
				if err == nil && !updated.Archived.ValueBool() {
					err = errors.New("Backlog did not confirm the archive setting")
				}
				if err == nil {
					*v = updated
				}
			}
			if err != nil {
				// archived holds the configured target. Refresh reads the actual
				// flag, allowing the next apply to reconcile the same version.
				v.Archived = archived
				v.ObservedArchived = types.BoolNull()
				resp.Diagnostics.AddWarning("Version created; archiving was not confirmed", fmt.Sprintf("Version %d was created. Run a normal plan and apply to reconcile its archive status. %s", v.ID.ValueInt64(), err))
			}
			resp.Diagnostics.Append(resp.State.Set(ctx, v)...)
		}
	}
}
func (r *childResource) write(ctx context.Context, m, inputs childModel, id int64) diag.Diagnostics {
	form, d := inputs.form(ctx, id == 0)
	if d.HasError() {
		return d
	}
	obj, err := r.client.WriteChild(ctx, r.collection, m.identity().ProjectID.ValueInt64(), id, form)
	if err == nil && id != 0 {
		err = verifyCollectionClears(form, obj)
	}
	if err == nil {
		err = m.load(ctx, obj)
	}
	if err != nil {
		d.AddError("Could not write Backlog "+r.name, err.Error())
	}
	return d
}

// Verify explicit clears on PATCH. Some Backlog deployments may accept a
// form without applying an empty repeated parameter.
func verifyCollectionClears(form url.Values, obj client.ChildObject) error {
	for _, key := range []string{"activityTypeIds", "applicableIssueTypes", "items"} {
		values := form[key+"[]"]
		if len(values) != 1 || values[0] != "" {
			continue
		}
		var result []json.RawMessage
		raw := obj[key]
		if len(raw) == 0 || string(raw) == "null" || json.Unmarshal(raw, &result) != nil || len(result) != 0 {
			return fmt.Errorf("Backlog did not confirm clearing %s in the update response; refresh to inspect the current value", key)
		}
	}
	return nil
}

func (r *childResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	m := r.model()
	resp.Diagnostics.Append(req.State.Get(ctx, m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	i := m.identity()
	obj, err := r.client.ReadChild(ctx, r.collection, i.ProjectID.ValueInt64(), i.ID.ValueInt64())
	if errors.Is(err, client.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err == nil {
		err = m.load(ctx, obj)
	}
	if err != nil {
		resp.Diagnostics.AddError("Could not read Backlog "+r.name, err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, m)...)
}
func (r *childResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	m := r.model()
	resp.Diagnostics.Append(req.Plan.Get(ctx, m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	inputs := r.model()
	resp.Diagnostics.Append(req.Config.Get(ctx, inputs)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(r.write(ctx, m, inputs, m.identity().ID.ValueInt64())...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, m)...)
}
func (r *childResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	m := r.model()
	resp.Diagnostics.Append(req.State.Get(ctx, m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	i := m.identity()
	var form url.Values
	var substitute int64
	var key, attribute string
	switch v := m.(type) {
	case *issueTypeModel:
		substitute, key, attribute = v.SubstituteIssueTypeID.ValueInt64(), "substituteIssueTypeId", "substitute_issue_type_id"
	case *statusModel:
		substitute, key, attribute = v.SubstituteStatusID.ValueInt64(), "substituteStatusId", "substitute_status_id"
	}
	if key != "" {
		if substitute <= 0 || substitute == i.ID.ValueInt64() {
			resp.Diagnostics.AddError("Missing or invalid substitute", fmt.Sprintf("Set %s to another ID in the same project and apply before destroying this resource.", attribute))
			return
		}
		form = url.Values{key: {strconv.FormatInt(substitute, 10)}}
	}
	err := r.client.DeleteChild(ctx, r.collection, i.ProjectID.ValueInt64(), i.ID.ValueInt64(), form)
	if err != nil && !errors.Is(err, client.ErrNotFound) {
		resp.Diagnostics.AddError("Could not delete Backlog "+r.name, err.Error())
	}
}
func (r *childResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	p, c, _ := strings.Cut(req.ID, "/")
	project, e := strconv.ParseInt(p, 10, 64)
	id, f := strconv.ParseInt(c, 10, 64)
	if e != nil || f != nil || project <= 0 || id <= 0 {
		resp.Diagnostics.AddError("Invalid import identifier", fmt.Sprintf("Import %s using project_id/object_id (two positive integers).", r.name))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("project_id"), project)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
}
