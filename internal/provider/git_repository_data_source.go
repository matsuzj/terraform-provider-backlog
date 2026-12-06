package provider

import (
	"context"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/matsuzj/terraform-provider-backlog/internal/client"
)

type gitRepositoryDataSource struct {
	list   bool
	client *client.Client
}

func newGitRepositoriesDataSource() datasource.DataSource {
	return &gitRepositoryDataSource{list: true}
}
func newGitRepositoryDataSource() datasource.DataSource { return &gitRepositoryDataSource{} }

func (d *gitRepositoryDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_git_repository"
	if d.list {
		resp.TypeName = req.ProviderTypeName + "_git_repositories"
	}
}

func (d *gitRepositoryDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	fields := map[string]schema.Attribute{
		"id":              schema.Int64Attribute{Computed: true, MarkdownDescription: "Repository ID."},
		"name":            schema.StringAttribute{Computed: true, MarkdownDescription: "Repository name."},
		"http_url":        schema.StringAttribute{Computed: true, MarkdownDescription: "HTTP(S) clone URL, when available."},
		"ssh_url":         schema.StringAttribute{Computed: true, MarkdownDescription: "SSH clone URL, when available."},
		"hook_configured": schema.BoolAttribute{Computed: true, Description: "Whether the repository has a Git webhook destination configured."},
	}
	project := schema.Int64Attribute{Required: true, Validators: []validator.Int64{int64validator.AtLeast(1)}, MarkdownDescription: "Positive numeric ID of the Backlog project."}
	if d.list {
		resp.Schema.MarkdownDescription = "Lists Git repositories in a Backlog project. Use `backlog_git_repository` to look up one repository by ID or name."
		resp.Schema.Attributes = map[string]schema.Attribute{
			"project_id":   project,
			"repositories": schema.ListNestedAttribute{Computed: true, MarkdownDescription: "Repositories in the project. Each entry contains the following attributes.", NestedObject: schema.NestedAttributeObject{Attributes: fields}},
		}
		return
	}
	resp.Schema.MarkdownDescription = "Looks up a Git repository in a Backlog project. Use `backlog_git_repositories` to list repositories in the project."
	fields["project_id"] = project
	fields["id"] = schema.Int64Attribute{Optional: true, Computed: true, Validators: []validator.Int64{int64validator.AtLeast(1), int64validator.ExactlyOneOf(path.MatchRoot("name"))}, MarkdownDescription: "Positive numeric ID of the Git repository. The data source also returns this value."}
	fields["name"] = schema.StringAttribute{Optional: true, Computed: true, Validators: []validator.String{stringvalidator.LengthAtLeast(1)}, MarkdownDescription: "Repository name. The data source also returns this value."}
	resp.Schema.Attributes = fields
}

func (d *gitRepositoryDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	resp.Diagnostics.Append(configureClient(req.ProviderData, &d.client)...)
}

type GitRepositoryFields struct {
	ID             types.Int64  `tfsdk:"id"`
	Name           types.String `tfsdk:"name"`
	HTTPURL        types.String `tfsdk:"http_url"`
	SSHURL         types.String `tfsdk:"ssh_url"`
	HookConfigured types.Bool   `tfsdk:"hook_configured"`
}

func decodeGitRepository(obj client.ChildObject) (GitRepositoryFields, error) {
	d := childDecoder{object: obj}
	repo := GitRepositoryFields{
		ID:      types.Int64PointerValue(childValue[int64](&d, "id", true)),
		Name:    types.StringPointerValue(childValue[string](&d, "name", true)),
		HTTPURL: types.StringPointerValue(childValue[string](&d, "httpUrl", false)),
		SSHURL:  types.StringPointerValue(childValue[string](&d, "sshUrl", false)),
	}
	hook := childValue[string](&d, "hookUrl", false)
	repo.HookConfigured = types.BoolValue(hook != nil && *hook != "")
	return repo, d.err
}

func (d *gitRepositoryDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var project types.Int64
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("project_id"), &project)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if d.list {
		objects, err := d.client.ListChildren(ctx, client.GitRepositories, project.ValueInt64())
		if err != nil {
			resp.Diagnostics.AddError("Could not list Git repositories", err.Error())
			return
		}
		items := make([]GitRepositoryFields, 0, len(objects))
		for _, obj := range objects {
			repo, err := decodeGitRepository(obj)
			if err != nil {
				resp.Diagnostics.AddError("Invalid Git repository", err.Error())
				return
			}
			items = append(items, repo)
		}
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("project_id"), project)...)
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("repositories"), items)...)
		return
	}
	var id types.Int64
	var name types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("id"), &id)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("name"), &name)...)
	if resp.Diagnostics.HasError() {
		return
	}
	selector := name.ValueString()
	if !id.IsNull() {
		selector = strconv.FormatInt(id.ValueInt64(), 10)
	}
	obj, err := d.client.GetGitRepository(ctx, project.ValueInt64(), selector)
	if err != nil {
		resp.Diagnostics.AddError("Could not read Git repository", err.Error())
		return
	}
	repo, err := decodeGitRepository(obj)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Git repository", err.Error())
		return
	}
	if (!id.IsNull() && !repo.ID.Equal(id)) || (!name.IsNull() && !repo.Name.Equal(name)) {
		resp.Diagnostics.AddError("Unexpected Git repository", "Backlog returned a different repository than requested.")
		return
	}
	state := struct {
		ProjectID types.Int64 `tfsdk:"project_id"`
		GitRepositoryFields
	}{project, repo}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}
