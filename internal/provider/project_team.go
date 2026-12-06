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

type teamModel struct {
	ChildIdentity
	TeamID types.Int64 `tfsdk:"team_id"`
}

func newTeamResource() resource.Resource {
	return &childResource{
		name: "project_team", collection: client.Teams,
		description:   "Adds an existing Backlog team to a project. A space or project administrator can add the team. [Backlog API](https://developer.nulab.com/ja/docs/backlog/api/2/add-project-team/)",
		idDescription: "Same value as `team_id`.",
		model:         func() childModel { return &teamModel{} },
		attributes:    map[string]schema.Attribute{"team_id": immutableID("Numeric ID of the existing team.")},
	}
}

func (m *teamModel) form(_ context.Context, _ bool) (url.Values, diag.Diagnostics) {
	return url.Values{"teamId": {fmt.Sprint(m.TeamID.ValueInt64())}}, nil
}

func (m *teamModel) load(_ context.Context, obj client.ChildObject) error {
	id, err := obj.ID()
	m.ID = types.Int64Value(id)
	m.TeamID = m.ID
	return err
}
