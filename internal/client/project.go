package client

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// Project is the project representation returned by Backlog API v2.
type Project struct {
	ID                                int64  `json:"id"`
	ProjectKey                        string `json:"projectKey"`
	Name                              string `json:"name"`
	ChartEnabled                      bool   `json:"chartEnabled"`
	UseResolvedForChart               bool   `json:"useResolvedForChart"`
	SubtaskingEnabled                 bool   `json:"subtaskingEnabled"`
	GrandchildIssueEnabled            bool   `json:"grandchildIssueEnabled"`
	ProjectLeaderCanEditProjectLeader bool   `json:"projectLeaderCanEditProjectLeader"`
	UseWiki                           bool   `json:"useWiki"`
	UseDocument                       bool   `json:"useDocument"`
	UseFileSharing                    bool   `json:"useFileSharing"`
	UseWikiTreeView                   bool   `json:"useWikiTreeView"`
	UseSubversion                     bool   `json:"useSubversion"`
	UseGit                            bool   `json:"useGit"`
	UseOriginalImageSizeAtWiki        bool   `json:"useOriginalImageSizeAtWiki"`
	TextFormattingRule                string `json:"textFormattingRule"`
	Archived                          bool   `json:"archived"`
	DisplayOrder                      int64  `json:"displayOrder"`
	UseDevAttributes                  bool   `json:"useDevAttributes"`
}

type ProjectInput struct {
	ProjectKey                        string
	Name                              string
	ChartEnabled                      *bool
	UseResolvedForChart               *bool
	SubtaskingEnabled                 *bool
	GrandchildIssueEnabled            *bool
	ProjectLeaderCanEditProjectLeader *bool
	UseWiki                           *bool
	UseDocument                       *bool
	UseFileSharing                    *bool
	UseWikiTreeView                   *bool
	UseSubversion                     *bool
	UseGit                            *bool
	UseOriginalImageSizeAtWiki        *bool
	TextFormattingRule                *string
	Archived                          *bool
	UseDevAttributes                  *bool
}

func (c *Client) CreateProject(ctx context.Context, input ProjectInput) (*Project, error) {
	form := projectForm(input)
	form.Set("key", input.ProjectKey)
	form.Set("name", input.Name)
	form.Del("archived") // Add Project does not accept archived.
	var project Project
	if err := c.do(ctx, http.MethodPost, "projects", form, &project); err != nil {
		return nil, err
	}
	return &project, nil
}

func (c *Client) GetProject(ctx context.Context, idOrKey string) (*Project, error) {
	var project Project
	if err := c.do(ctx, http.MethodGet, "projects/"+url.PathEscape(idOrKey), nil, &project); err != nil {
		return nil, err
	}
	return &project, nil
}

func (c *Client) UpdateProject(ctx context.Context, id int64, input ProjectInput) (*Project, error) {
	form := projectForm(input)
	if input.ProjectKey != "" {
		form.Set("key", input.ProjectKey)
	}
	if input.Name != "" {
		form.Set("name", input.Name)
	}
	var project Project
	if err := c.do(ctx, http.MethodPatch, "projects/"+strconv.FormatInt(id, 10), form, &project); err != nil {
		return nil, err
	}
	return &project, nil
}

func (c *Client) DeleteProject(ctx context.Context, id int64) error {
	var project Project
	return c.do(ctx, http.MethodDelete, "projects/"+strconv.FormatInt(id, 10), nil, &project)
}

func projectForm(input ProjectInput) url.Values {
	form := make(url.Values)
	setBool := func(name string, value *bool) {
		if value != nil {
			form.Set(name, strconv.FormatBool(*value))
		}
	}
	setBool("chartEnabled", input.ChartEnabled)
	setBool("useResolvedForChart", input.UseResolvedForChart)
	setBool("subtaskingEnabled", input.SubtaskingEnabled)
	setBool("grandchildIssueEnabled", input.GrandchildIssueEnabled)
	setBool("projectLeaderCanEditProjectLeader", input.ProjectLeaderCanEditProjectLeader)
	setBool("useWiki", input.UseWiki)
	setBool("useDocument", input.UseDocument)
	setBool("useFileSharing", input.UseFileSharing)
	setBool("useWikiTreeView", input.UseWikiTreeView)
	setBool("useSubversion", input.UseSubversion)
	setBool("useGit", input.UseGit)
	setBool("useOriginalImageSizeAtWiki", input.UseOriginalImageSizeAtWiki)
	setBool("archived", input.Archived)
	setBool("useDevAttributes", input.UseDevAttributes)
	if input.TextFormattingRule != nil {
		form.Set("textFormattingRule", *input.TextFormattingRule)
	}
	return form
}
