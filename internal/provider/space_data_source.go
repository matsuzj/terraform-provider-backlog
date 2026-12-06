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
	fields := map[string]schema.Attribute{
		"id":   schema.Int64Attribute{Computed: true},
		"name": schema.StringAttribute{Computed: true},
	}
	if !d.teams {
		fields["user_id"] = schema.StringAttribute{Computed: true, Description: "Login user ID (Backlog userId)."}
	}
	resp.Schema = schema.Schema{Attributes: map[string]schema.Attribute{
		"items": schema.ListNestedAttribute{Computed: true, NestedObject: schema.NestedAttributeObject{Attributes: fields}},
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
		detail := err.Error()
		if errors.Is(err, client.ErrForbidden) {
			detail += "\n\nListing " + d.kind() + " requires a Backlog space administrator or project administrator API key."
		}
		resp.Diagnostics.AddError("Could not list "+d.kind(), detail)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("items"), items)...)
}
