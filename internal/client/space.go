package client

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
)

// User keeps only the identifying fields; personal data such as mailAddress is discarded.
type User struct {
	ID     int64  `json:"id"`
	UserID string `json:"userId"`
	Name   string `json:"name"`
}

// Team keeps only the identifying fields; members are discarded.
type Team struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

const teamPageSize = 100

func (c *Client) ListUsers(ctx context.Context) ([]User, error) {
	var users []User
	if err := c.do(ctx, http.MethodGet, "users", nil, &users); err != nil {
		return nil, err
	}
	if users == nil {
		return nil, errors.New("expected a list of users")
	}
	return users, nil
}

func (c *Client) ListTeams(ctx context.Context) ([]Team, error) {
	teams := []Team{}
	seen := map[int64]bool{}
	for {
		query := url.Values{"count": {strconv.Itoa(teamPageSize)}, "offset": {strconv.Itoa(len(teams))}}
		var page []Team
		if err := c.doQuery(ctx, http.MethodGet, "teams", query, nil, &page); err != nil {
			return nil, err
		}
		if page == nil {
			return nil, errors.New("expected a list of teams")
		}
		advanced := false
		for _, t := range page {
			if !seen[t.ID] {
				seen[t.ID] = true
				advanced = true
			}
		}
		teams = append(teams, page...)
		if len(page) < teamPageSize {
			return teams, nil
		}
		if !advanced {
			return nil, errors.New("team pagination is not advancing: a full page contained no new team IDs")
		}
	}
}
