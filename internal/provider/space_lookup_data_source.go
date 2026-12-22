package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/matsuzj/terraform-provider-backlog/internal/client"
)

type spaceLookupDataSource struct {
	team   bool
	client *client.Client
}

func newUserDataSource() datasource.DataSource { return &spaceLookupDataSource{} }
func newTeamDataSource() datasource.DataSource { return &spaceLookupDataSource{team: true} }

func (d *spaceLookupDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user"
	if d.team {
		resp.TypeName = req.ProviderTypeName + "_team"
	}
}

func (d *spaceLookupDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	key := "user_id"
	description := "Looks up one user in the Backlog space. Specify exactly one of `id` or `user_id`."
	idDescription := "Positive numeric Backlog user ID."
	keyDescription := "Login user ID (Backlog userId). The match is exact and case-sensitive."
	if d.team {
		key = "name"
		description = "Looks up one team in the Backlog space. Specify exactly one of `id` or `name`."
		idDescription = "Positive numeric Backlog team ID."
		keyDescription = "Team name. The match is exact and case-sensitive and must identify a single team."
	}
	fields := map[string]schema.Attribute{
		"id": schema.Int64Attribute{
			Optional: true, Computed: true, MarkdownDescription: idDescription,
			Validators: []validator.Int64{int64validator.AtLeast(1), int64validator.ExactlyOneOf(path.MatchRoot(key))},
		},
		key: schema.StringAttribute{
			Optional: true, Computed: true, MarkdownDescription: keyDescription,
			Validators: []validator.String{stringvalidator.LengthAtLeast(1)},
		},
	}
	if !d.team {
		fields["name"] = schema.StringAttribute{Computed: true, MarkdownDescription: "User display name."}
	}
	resp.Schema = schema.Schema{MarkdownDescription: description, Attributes: fields}
}

func (d *spaceLookupDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	resp.Diagnostics.Append(configureClient(req.ProviderData, &d.client)...)
}

func (d *spaceLookupDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	kind, key := "user", "user_id"
	if d.team {
		kind, key = "team", "name"
	}
	var id types.Int64
	var value types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("id"), &id)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root(key), &value)...)
	if resp.Diagnostics.HasError() {
		return
	}
	matches := func(candidateID int64, candidateValue string) bool {
		if !id.IsNull() {
			return candidateID == id.ValueInt64()
		}
		return candidateValue == value.ValueString()
	}
	var count int
	var matchID int64
	var name, userID string
	if d.team {
		teams, err := d.client.ListTeams(ctx)
		if err != nil {
			resp.Diagnostics.AddError("Could not list teams", spaceListErrorDetail("teams", err))
			return
		}
		for _, team := range teams {
			if matches(team.ID, team.Name) {
				count++
				matchID, name = team.ID, team.Name
			}
		}
	} else {
		users, err := d.client.ListUsers(ctx)
		if err != nil {
			resp.Diagnostics.AddError("Could not list users", spaceListErrorDetail("users", err))
			return
		}
		for _, user := range users {
			if matches(user.ID, user.UserID) {
				count++
				matchID, name, userID = user.ID, user.Name, user.UserID
			}
		}
	}
	if count != 1 {
		selector := fmt.Sprintf("%s = %q", key, value.ValueString())
		if !id.IsNull() {
			selector = fmt.Sprintf("id = %d", id.ValueInt64())
		}
		if count == 0 {
			resp.Diagnostics.AddError("Backlog "+kind+" not found", "No "+kind+" matched "+selector+".")
		} else {
			resp.Diagnostics.AddError("Multiple Backlog "+kind+"s found", "Multiple "+kind+"s matched "+selector+".")
		}
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), matchID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), name)...)
	if !d.team {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("user_id"), userID)...)
	}
}
