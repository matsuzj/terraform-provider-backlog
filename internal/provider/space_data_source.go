package provider

import (
	"context"
	"errors"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/matsuzj/terraform-provider-backlog/internal/client"
)

// State keeps id, user_id and name for users, and id and name for teams; mailAddress, members and other fields are not stored.
type spaceDataSource struct {
	teams  bool
	client *client.Client
}

func newUsersDataSource() datasource.DataSource { return &spaceDataSource{} }
func newTeamsDataSource() datasource.DataSource { return &spaceDataSource{teams: true} }

func (d *spaceDataSource) kind() string {
	if d.teams {
		return "teams"
	}
	return "users"
}

func (d *spaceDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + d.kind()
}

func (d *spaceDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	description := "Lists the users in the Backlog space, not only the members of one project. Use it to find the numeric ID to pass to `backlog_project_user` or `backlog_project_administrator`. To list only the direct members of one project, use `backlog_project_users`. The API key must belong to a space administrator or a project administrator. Otherwise Backlog returns HTTP 403 and the read fails with a permission error."
	itemsDescription := "Users in the space. Each entry contains the following attributes."
	idDescription := "Numeric Backlog user ID. Use this value for `user_id` on project membership resources."
	nameDescription := "Display name."
	if d.teams {
		description = "Lists the teams in the Backlog space, not only the teams assigned to one project. Use it to find the team ID to pass to `backlog_project_team`. To list only the teams assigned to one project, use `backlog_project_teams`. The API key must belong to a space administrator or a project administrator. Otherwise Backlog returns HTTP 403 and the read fails with a permission error."
		itemsDescription = "Teams in the space. The provider reads 100 teams per request until a page has fewer than 100 teams. Each entry contains the following attributes."
		idDescription = "Numeric Backlog team ID. Use this value for `team_id` on `backlog_project_team`."
		nameDescription = "Team name."
	}
	fields := map[string]schema.Attribute{
		"id":   schema.Int64Attribute{Computed: true, MarkdownDescription: idDescription},
		"name": schema.StringAttribute{Computed: true, MarkdownDescription: nameDescription},
	}
	if !d.teams {
		fields["user_id"] = schema.StringAttribute{Computed: true, Description: "Login user ID (Backlog userId)."}
	}
	resp.Schema = schema.Schema{MarkdownDescription: description, Attributes: map[string]schema.Attribute{
		"items": schema.ListNestedAttribute{Computed: true, MarkdownDescription: itemsDescription, NestedObject: schema.NestedAttributeObject{Attributes: fields}},
	}}
}

func (d *spaceDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	resp.Diagnostics.Append(configureClient(req.ProviderData, &d.client)...)
}

func (d *spaceDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	var items any
	var err error
	if d.teams {
		type entry struct {
			ID   int64  `tfsdk:"id"`
			Name string `tfsdk:"name"`
		}
		var teams []client.Team
		teams, err = d.client.ListTeams(ctx)
		list := make([]entry, len(teams))
		for i, t := range teams {
			list[i] = entry{t.ID, t.Name}
		}
		items = list
	} else {
		type entry struct {
			ID     int64  `tfsdk:"id"`
			UserID string `tfsdk:"user_id"`
			Name   string `tfsdk:"name"`
		}
		var users []client.User
		users, err = d.client.ListUsers(ctx)
		list := make([]entry, len(users))
		for i, u := range users {
			list[i] = entry{u.ID, u.UserID, u.Name}
		}
		items = list
	}
	if err != nil {
		resp.Diagnostics.AddError("Could not list "+d.kind(), spaceListErrorDetail(d.kind(), err))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("items"), items)...)
}

func spaceListErrorDetail(kind string, err error) string {
	detail := err.Error()
	if errors.Is(err, client.ErrForbidden) {
		detail += "\n\nListing " + kind + " requires a Backlog space administrator or project administrator API key."
	}
	return detail
}
