package provider

import (
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type projectModel struct {
	ID                                types.Int64  `tfsdk:"id"`
	ProjectKey                        types.String `tfsdk:"project_key"`
	Name                              types.String `tfsdk:"name"`
	ChartEnabled                      types.Bool   `tfsdk:"chart_enabled"`
	UseResolvedForChart               types.Bool   `tfsdk:"use_resolved_for_chart"`
	SubtaskingEnabled                 types.Bool   `tfsdk:"subtasking_enabled"`
	GrandchildIssueEnabled            types.Bool   `tfsdk:"grandchild_issue_enabled"`
	ProjectLeaderCanEditProjectLeader types.Bool   `tfsdk:"project_leader_can_edit_project_leader"`
	UseWiki                           types.Bool   `tfsdk:"use_wiki"`
	UseDocument                       types.Bool   `tfsdk:"use_document"`
	UseFileSharing                    types.Bool   `tfsdk:"use_file_sharing"`
	UseWikiTreeView                   types.Bool   `tfsdk:"use_wiki_tree_view"`
	UseSubversion                     types.Bool   `tfsdk:"use_subversion"`
	UseGit                            types.Bool   `tfsdk:"use_git"`
	UseOriginalImageSizeAtWiki        types.Bool   `tfsdk:"use_original_image_size_at_wiki"`
	TextFormattingRule                types.String `tfsdk:"text_formatting_rule"`
	Archived                          types.Bool   `tfsdk:"archived"`
	DisplayOrder                      types.Int64  `tfsdk:"display_order"`
	UseDevAttributes                  types.Bool   `tfsdk:"use_dev_attributes"`
}

func projectKeyValidators() []validator.String {
	return []validator.String{
		stringvalidator.RegexMatches(projectKeyPattern, "must contain only uppercase letters (A-Z), numbers (0-9), and underscores (_)"),
	}
}

func formattingRuleValidators() []validator.String {
	return []validator.String{stringvalidator.OneOf("backlog", "markdown")}
}
