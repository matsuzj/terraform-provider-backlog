package client

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
)

func (c *Client) ListProjects(ctx context.Context, archived, all *bool) ([]Project, error) {
	query := url.Values{}
	if archived != nil {
		query.Set("archived", strconv.FormatBool(*archived))
	}
	if all != nil {
		query.Set("all", strconv.FormatBool(*all))
	}
	var projects []Project
	if err := c.doQuery(ctx, http.MethodGet, "projects", query, nil, &projects); err != nil {
		return nil, err
	}
	if projects == nil {
		return nil, errors.New("expected a list of projects")
	}
	return projects, nil
}

// StatusOrder returns the current order, or sets it when desired is supplied.
func (c *Client) StatusOrder(ctx context.Context, project int64, desired []int64) ([]int64, error) {
	endpoint := fmt.Sprintf("projects/%d/statuses", project)
	method := http.MethodGet
	var form url.Values
	if desired != nil {
		method = http.MethodPatch
		endpoint += "/updateDisplayOrder"
		form = url.Values{}
		for _, id := range desired {
			form.Add("statusId[]", strconv.FormatInt(id, 10))
		}
	}
	var statuses []struct {
		ID           int64  `json:"id"`
		DisplayOrder *int64 `json:"displayOrder"`
	}
	if err := c.do(ctx, method, endpoint, form, &statuses); err != nil {
		return nil, err
	}
	if len(statuses) == 0 {
		return nil, errors.New("expected project statuses")
	}
	seen := make(map[int64]bool, len(statuses))
	for _, s := range statuses {
		if s.ID <= 0 || seen[s.ID] || s.DisplayOrder == nil {
			return nil, errors.New("invalid status in Backlog display order")
		}
		seen[s.ID] = true
	}
	sort.SliceStable(statuses, func(i, j int) bool { return *statuses[i].DisplayOrder < *statuses[j].DisplayOrder })
	ids := make([]int64, len(statuses))
	for i, status := range statuses {
		ids[i] = status.ID
	}
	return ids, nil
}
