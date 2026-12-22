package provider

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/matsuzj/terraform-provider-backlog/internal/client"
)

var _ provider.Provider = &backlogProvider{}

type backlogProvider struct {
	version       string
	clientOptions []client.Option
}

type providerModel struct {
	BaseURL types.String `tfsdk:"base_url"`
	APIKey  types.String `tfsdk:"api_key"`
}

// New returns a Terraform Plugin Framework provider factory.
func New(version string) func() provider.Provider {
	return func() provider.Provider { return &backlogProvider{version: version} }
}

func (p *backlogProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "backlog"
	resp.Version = p.version
}

func (p *backlogProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Configure access to a Nulab Backlog space. Configuration takes precedence over `BACKLOG_BASE_URL` and `BACKLOG_API_KEY`.",
		Attributes: map[string]schema.Attribute{
			"base_url": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "The final HTTPS URL of the Backlog space, such as `https://example.backlog.com`. When omitted, the provider reads `BACKLOG_BASE_URL`. The provider stops at redirects.",
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile(`^https://`), "must be an HTTPS URL"),
				},
			},
			"api_key": schema.StringAttribute{
				Optional:            true,
				Sensitive:           true,
				MarkdownDescription: "The Backlog API key. When omitted, the provider reads `BACKLOG_API_KEY`. The provider sends it in the `Backlog-API-Key` request header.",
			},
		},
	}
}

func (p *backlogProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if config.BaseURL.IsUnknown() || config.APIKey.IsUnknown() {
		resp.Diagnostics.AddError("Unknown Backlog provider configuration", "The base_url and api_key values must be known before the provider can be configured.")
		return
	}

	baseURL := valueOrEnv(config.BaseURL, "BACKLOG_BASE_URL")
	apiKey := valueOrEnv(config.APIKey, "BACKLOG_API_KEY")
	if strings.TrimSpace(baseURL) == "" {
		resp.Diagnostics.AddError("Missing Backlog base URL", "Set base_url in the provider configuration or set BACKLOG_BASE_URL.")
	}
	if strings.TrimSpace(apiKey) == "" {
		resp.Diagnostics.AddError("Missing Backlog API key", "Set api_key in the provider configuration or set BACKLOG_API_KEY.")
	}
	if resp.Diagnostics.HasError() {
		return
	}

	options := append([]client.Option{client.WithUserAgent("terraform-provider-backlog/" + p.version)}, p.clientOptions...)
	apiClient, err := client.New(baseURL, apiKey, options...)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Backlog provider configuration", err.Error())
		return
	}
	resp.ResourceData = apiClient
	resp.DataSourceData = apiClient
}

func valueOrEnv(value types.String, envName string) string {
	if !value.IsNull() {
		return value.ValueString()
	}
	return os.Getenv(envName)
}

func (p *backlogProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{NewProjectResource, newCategoryResource, newIssueTypeResource, newVersionResource, newMemberResource, newAdministratorResource, newTeamResource, newStatusResource, newStatusOrderResource, newCustomFieldResource, newWebhookResource}
}

func (p *backlogProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewProjectDataSource, newProjectsDataSource, newGitRepositoryDataSource, newGitRepositoriesDataSource,
		newUsersDataSource, newTeamsDataSource,
		newUserDataSource, newTeamDataSource,
		collectionDataSource("administrators", "Lists users with administrator privileges in the project. Each ID is a Backlog user ID.", client.Administrators),
		collectionDataSource("teams", "Lists the teams assigned to the project.", client.Teams),
		collectionDataSource("users", "Lists direct project members. Membership inherited through a team is excluded.", client.Members),
		collectionDataSource("statuses", "Lists the built-in and custom statuses available in the project.", client.Statuses),
		collectionDataSource("issue_types", "Lists the project's issue types and their IDs.", client.IssueTypes),
		collectionDataSource("versions", "Lists the project's versions and milestones.", client.Versions),
		collectionDataSource("categories", "Lists the categories defined for the project.", client.Categories),
		collectionDataSource("custom_fields", "Lists the custom fields defined for the project.", client.CustomFields),
		collectionDataSource("webhooks", "Lists the project's webhook subscriptions.", client.Webhooks),
	}
}

func configureClient(data any, target **client.Client) diag.Diagnostics {
	var diagnostics diag.Diagnostics
	if data == nil {
		return diagnostics
	}
	configured, ok := data.(*client.Client)
	if !ok {
		diagnostics.AddError("Unexpected provider data type", fmt.Sprintf("Expected *client.Client, got %T. Please report this provider bug.", data))
		return diagnostics
	}
	*target = configured
	return diagnostics
}
