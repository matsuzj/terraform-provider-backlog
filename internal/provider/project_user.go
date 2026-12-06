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

type memberModel struct {
	ChildIdentity
	UserID types.Int64 `tfsdk:"user_id"`
}

func newMemberResource() resource.Resource {
	return projectUserRole("project_user", "Direct project membership belongs to the project identified by `project_id`. Changing the project replaces the resource. A space or project administrator can add a direct member. [Backlog API](https://developer.nulab.com/ja/docs/backlog/api/2/add-project-user/)", client.Members)
}

func newAdministratorResource() resource.Resource {
	return projectUserRole("project_administrator", "Grants project administrator privileges to an existing project member. The API lists space administrator access for granting this role. [Backlog API](https://developer.nulab.com/ja/docs/backlog/api/2/add-project-administrator/)", client.Administrators)
}

func projectUserRole(name, description string, collection client.ProjectCollection) resource.Resource {
	return &childResource{
		name:          name,
		description:   description,
		idDescription: "Same value as `user_id`.",
		collection:    collection,
		model:         func() childModel { return &memberModel{} },
		attributes: map[string]schema.Attribute{
			"user_id": immutableID("Numeric Backlog user ID."),
		},
	}
}

func (m *memberModel) form(ctx context.Context, create bool) (url.Values, diag.Diagnostics) {
	f := url.Values{}
	var d diag.Diagnostics

	if !m.UserID.IsUnknown() && !m.UserID.IsNull() {
		f.Set("userId", fmt.Sprint(m.UserID.ValueInt64()))
	}
	return f, d
}

func (m *memberModel) load(ctx context.Context, obj client.ChildObject) error {
	d := childDecoder{object: obj}
	m.ID = types.Int64PointerValue(childValue[int64](&d, "id", true))
	m.UserID = m.ID
	return d.err
}
