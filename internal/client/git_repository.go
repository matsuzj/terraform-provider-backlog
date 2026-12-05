package client

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

func (c *Client) GetGitRepository(ctx context.Context, project int64, selector string) (ChildObject, error) {
	// doQuery encodes URL.Path. The repository selector occupies one path segment.
	if selector == "" || selector == "." || selector == ".." || strings.ContainsAny(selector, "/\\") {
		return nil, errors.New("expected a repository ID or name in a single path segment")
	}
	endpoint := fmt.Sprintf("projects/%d/%s/%s", project, GitRepositories, selector)
	var repo ChildObject
	if err := c.do(ctx, http.MethodGet, endpoint, nil, &repo); err != nil {
		return nil, err
	}
	return repo, nil
}
