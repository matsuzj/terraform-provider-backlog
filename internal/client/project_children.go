package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
)

// ChildObject retains only the response fields consumed by a resource.
type ChildObject map[string]json.RawMessage

func (o ChildObject) ID() (int64, error) {
	var id int64
	if json.Unmarshal(o["id"], &id) != nil || id <= 0 {
		return 0, errors.New("Backlog returned an invalid object ID")
	}
	return id, nil
}

type ProjectCollection string

const (
	GitRepositories ProjectCollection = "git/repositories"
	Statuses        ProjectCollection = "statuses"
	Administrators  ProjectCollection = "administrators"
	Teams           ProjectCollection = "teams"
	IssueTypes      ProjectCollection = "issueTypes"
	Categories      ProjectCollection = "categories"
	Versions        ProjectCollection = "versions"
	Members         ProjectCollection = "users"
	CustomFields    ProjectCollection = "customFields"
	Webhooks        ProjectCollection = "webhooks"
)

func (c *Client) WriteChild(ctx context.Context, collection ProjectCollection, project, id int64, form url.Values) (ChildObject, error) {
	endpoint := fmt.Sprintf("projects/%d/%s", project, collection)
	method := http.MethodPost
	if id != 0 {
		endpoint += fmt.Sprintf("/%d", id)
		method = http.MethodPatch
	}
	var obj ChildObject
	if err := c.do(ctx, method, endpoint, form, &obj); err != nil {
		return nil, err
	}
	got, err := obj.ID()
	if err != nil {
		return nil, err
	}
	if id != 0 && id != got {
		return nil, errors.New("Backlog returned a different object ID")
	}
	return obj, nil
}

func (c *Client) ReadChild(ctx context.Context, collection ProjectCollection, project, id int64) (ChildObject, error) {
	endpoint := fmt.Sprintf("projects/%d/%s", project, collection)
	if collection == Webhooks {
		var obj ChildObject
		if err := c.do(ctx, http.MethodGet, fmt.Sprintf("%s/%d", endpoint, id), nil, &obj); err != nil {
			return nil, err
		}
		got, err := obj.ID()
		if err != nil || got != id {
			return nil, errors.New("invalid webhook response ID")
		}
		return obj, nil
	}
	objects, err := c.ListChildren(ctx, collection, project)
	if err != nil {
		return nil, err
	}
	for _, obj := range objects {
		got, err := obj.ID()
		if err != nil {
			return nil, err
		}
		if got == id {
			return obj, nil
		}
	}
	return nil, ErrNotFound
}

// ListChildren lists project settings. The members collection contains direct members only.
func (c *Client) ListChildren(ctx context.Context, collection ProjectCollection, project int64) ([]ChildObject, error) {
	endpoint := fmt.Sprintf("projects/%d/%s", project, collection)
	var objects []ChildObject
	query := url.Values{}
	if collection == Members {
		query.Set("excludeGroupMembers", "true")
	}
	if err := c.doQuery(ctx, http.MethodGet, endpoint, query, nil, &objects); err != nil {
		return nil, err
	}
	if objects == nil {
		return nil, errors.New("expected a Backlog collection")
	}
	return objects, nil
}

func (c *Client) DeleteChild(ctx context.Context, collection ProjectCollection, project, id int64, form url.Values) error {
	endpoint := fmt.Sprintf("projects/%d/%s", project, collection)
	switch collection {
	case Teams:
		form = url.Values{"teamId": {fmt.Sprint(id)}}
	case Administrators, Members:
		form = url.Values{"userId": {fmt.Sprint(id)}}
	default:
		endpoint += fmt.Sprintf("/%d", id)
	}
	return c.do(ctx, http.MethodDelete, endpoint, form, nil)
}
