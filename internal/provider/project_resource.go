package provider

import (
	"context"
	"errors"
	"regexp"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/matsuzj/terraform-provider-backlog/internal/client"
)

var projectKeyPattern = regexp.MustCompile(`^[A-Z0-9_]+$`)

var (
	_ resource.Resource                = &projectResource{}
	_ resource.ResourceWithConfigure   = &projectResource{}
	_ resource.ResourceWithImportState = &projectResource{}
)

type projectResource struct{ client *client.Client }

func NewProjectResource() resource.Resource { return &projectResource{} }

func (r *projectResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_project"
}

func (r *projectResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Backlog project. Creating and deleting projects requires a Backlog administrator.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Computed:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
				MarkdownDescription: "Integer. Stable numeric project ID assigned by Backlog.",
			},
			"project_key": schema.StringAttribute{
				Required:            true,
				Validators:          projectKeyValidators(),
				MarkdownDescription: "Project key. Uppercase letters, digits and underscores. Backlog supports updating this value in place.",
			},
			"name":                                   schema.StringAttribute{Required: true, MarkdownDescription: "Project name."},
			"chart_enabled":                          optionalComputedBool("Enable charts."),
			"use_resolved_for_chart":                 optionalComputedBool("Treat Resolved and later statuses as Closed in charts."),
			"subtasking_enabled":                     optionalComputedBool("Enable parent-child issues."),
			"grandchild_issue_enabled":               optionalComputedBool("Enable third-level subtasks. Effective only when subtasking_enabled is true."),
			"project_leader_can_edit_project_leader": optionalComputedBool("Allow project administrators to manage each other."),
			"use_wiki":                               optionalComputedBool("Enable Wiki."),
			"use_document":                           optionalComputedBool("Enable Documents."),
			"use_file_sharing":                       optionalComputedBool("Enable shared files."),
			"use_wiki_tree_view":                     optionalComputedBool("Enable Wiki tree view."),
			"use_subversion":                         optionalComputedBool("Enable Subversion."),
			"use_git":                                optionalComputedBool("Enable Git."),
			"use_original_image_size_at_wiki":        optionalComputedBool("Display Wiki images at their original size."),
			"text_formatting_rule": schema.StringAttribute{
				Optional: true, Computed: true,
				Validators:          formattingRuleValidators(),
				MarkdownDescription: "Text formatting rule: backlog or markdown.",
			},
			"archived":           optionalComputedBool("Whether the project is archived. Backlog applies this after creation."),
			"display_order":      schema.Int64Attribute{Computed: true, MarkdownDescription: "Integer. Server-managed display order."},
			"use_dev_attributes": optionalComputedBool("Enable priorities, versions, and milestones."),
		},
	}
}

func optionalComputedBool(description string) schema.BoolAttribute {
	return schema.BoolAttribute{Optional: true, Computed: true, MarkdownDescription: description}
}

func (r *projectResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	resp.Diagnostics.Append(configureClient(req.ProviderData, &r.client)...)
}

func (r *projectResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	if r.client == nil {
		resp.Diagnostics.AddError("Unconfigured Backlog client", "The provider has not been configured.")
		return
	}
	var plan projectModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	project, err := r.client.CreateProject(ctx, expandProject(plan))
	if err != nil {
		resp.Diagnostics.AddError("Unable to create Backlog project", err.Error())
		return
	}
	// archived is update-only in Backlog. Honor an explicitly configured true
	// value with a follow-up update.
	if !plan.Archived.IsNull() && !plan.Archived.IsUnknown() && plan.Archived.ValueBool() && !project.Archived {
		archived := true
		updated, err := r.client.UpdateProject(ctx, project.ID, client.ProjectInput{Archived: &archived})
		if err != nil {
			resp.Diagnostics.Append(resp.State.Set(ctx, flattenProject(project))...)
			resp.Diagnostics.AddError("Backlog project created but could not be archived", "The project exists with ID "+strconv.FormatInt(project.ID, 10)+". Terraform may mark it as tainted. To retry archiving without deleting and recreating the project, run terraform untaint <resource address> and then terraform apply. "+err.Error())
			return
		}
		project = updated
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, flattenProject(project))...)
}

func (r *projectResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	if r.client == nil {
		resp.Diagnostics.AddError("Unconfigured Backlog client", "The provider has not been configured.")
		return
	}
	var state projectModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	project, err := r.client.GetProject(ctx, strconv.FormatInt(state.ID.ValueInt64(), 10))
	if errors.Is(err, client.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read Backlog project", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, flattenProject(project))...)
}

func (r *projectResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	if r.client == nil {
		resp.Diagnostics.AddError("Unconfigured Backlog client", "The provider has not been configured.")
		return
	}
	var plan projectModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	project, err := r.client.UpdateProject(ctx, plan.ID.ValueInt64(), expandProject(plan))
	if err != nil {
		resp.Diagnostics.AddError("Unable to update Backlog project", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, flattenProject(project))...)
}

func (r *projectResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	if r.client == nil {
		resp.Diagnostics.AddError("Unconfigured Backlog client", "The provider has not been configured.")
		return
	}
	var state projectModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteProject(ctx, state.ID.ValueInt64()); err != nil && !errors.Is(err, client.ErrNotFound) {
		resp.Diagnostics.AddError("Unable to delete Backlog project", err.Error())
	}
}

func (r *projectResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil || id <= 0 {
		resp.Diagnostics.AddError("Invalid Backlog project import ID", "Use the positive numeric project ID, for example: terraform import backlog_project.example 12345")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
}

func expandProject(model projectModel) client.ProjectInput {
	return client.ProjectInput{
		ProjectKey: model.ProjectKey.ValueString(), Name: model.Name.ValueString(),
		ChartEnabled: boolPointer(model.ChartEnabled), UseResolvedForChart: boolPointer(model.UseResolvedForChart),
		SubtaskingEnabled: boolPointer(model.SubtaskingEnabled), GrandchildIssueEnabled: boolPointer(model.GrandchildIssueEnabled),
		ProjectLeaderCanEditProjectLeader: boolPointer(model.ProjectLeaderCanEditProjectLeader), UseWiki: boolPointer(model.UseWiki),
		UseDocument: boolPointer(model.UseDocument), UseFileSharing: boolPointer(model.UseFileSharing),
		UseWikiTreeView: boolPointer(model.UseWikiTreeView), UseSubversion: boolPointer(model.UseSubversion), UseGit: boolPointer(model.UseGit),
		UseOriginalImageSizeAtWiki: boolPointer(model.UseOriginalImageSizeAtWiki), TextFormattingRule: stringPointer(model.TextFormattingRule),
		Archived: boolPointer(model.Archived), UseDevAttributes: boolPointer(model.UseDevAttributes),
	}
}

func boolPointer(value types.Bool) *bool {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	v := value.ValueBool()
	return &v
}
func stringPointer(value types.String) *string {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	v := value.ValueString()
	return &v
}

func flattenProject(project *client.Project) projectModel {
	return projectModel{
		ID: types.Int64Value(project.ID), ProjectKey: types.StringValue(project.ProjectKey), Name: types.StringValue(project.Name),
		ChartEnabled: types.BoolValue(project.ChartEnabled), UseResolvedForChart: types.BoolValue(project.UseResolvedForChart),
		SubtaskingEnabled: types.BoolValue(project.SubtaskingEnabled), GrandchildIssueEnabled: types.BoolValue(project.GrandchildIssueEnabled),
		ProjectLeaderCanEditProjectLeader: types.BoolValue(project.ProjectLeaderCanEditProjectLeader), UseWiki: types.BoolValue(project.UseWiki),
		UseDocument: types.BoolValue(project.UseDocument), UseFileSharing: types.BoolValue(project.UseFileSharing),
		UseWikiTreeView: types.BoolValue(project.UseWikiTreeView), UseSubversion: types.BoolValue(project.UseSubversion), UseGit: types.BoolValue(project.UseGit),
		UseOriginalImageSizeAtWiki: types.BoolValue(project.UseOriginalImageSizeAtWiki), TextFormattingRule: types.StringValue(project.TextFormattingRule),
		Archived: types.BoolValue(project.Archived), DisplayOrder: types.Int64Value(project.DisplayOrder), UseDevAttributes: types.BoolValue(project.UseDevAttributes),
	}
}
