package gitlab

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"
)

// discoveryConnections are the user fields whose open MRs make a repo relevant (DISC-1).
var discoveryConnections = []string{"authoredMergeRequests", "assignedMergeRequests", "reviewRequestedMergeRequests"}

// One query per connection: glab paginates a single cursor.
const discoveryQuery = `query($username: String!, $endCursor: String) {
  user(username: $username) {
    %s(state: opened, first: 100, after: $endCursor) {
      pageInfo { hasNextPage endCursor }
      nodes { project { fullPath } }
    }
  }
}`

type discoveryPage struct {
	Data struct {
		User map[string]struct {
			Nodes []struct{ Project struct{ FullPath string } }
		}
	}
	Errors []struct{ Message string }
}

// Pending MR to-dos are readable for the authenticated user only (DISC-1).
const todoQuery = `query($endCursor: String) {
  currentUser {
    username
    todos(state: [pending], type: [MERGEREQUEST], first: 100, after: $endCursor) {
      pageInfo { hasNextPage endCursor }
      nodes { targetEntity { ... on MergeRequest { state project { fullPath } } } }
    }
  }
}`

type todoPage struct {
	Data struct {
		CurrentUser struct {
			Username string
			Todos    struct {
				Nodes []struct {
					TargetEntity struct {
						State   string
						Project struct{ FullPath string }
					}
				}
			}
		}
	}
	Errors []struct{ Message string }
}

// todoRepos returns the repos of username's pending to-dos on open MRs; none if username is not glab's user.
func (c Client) todoRepos(ctx context.Context, username string) ([]string, error) {
	out, err := c.glab(ctx, "api", "graphql", "--paginate", "--output", "ndjson", "-f", "query="+todoQuery)
	if err != nil {
		return nil, err
	}
	pages, err := decodeAll[todoPage](out)
	if err != nil {
		return nil, fmt.Errorf("parse GraphQL response: %w", err)
	}
	var repos []string
	for _, p := range pages {
		if len(p.Errors) > 0 {
			return nil, fmt.Errorf("discover to-dos: %s", p.Errors[0].Message)
		}
		if !strings.EqualFold(p.Data.CurrentUser.Username, username) {
			return nil, nil
		}
		for _, n := range p.Data.CurrentUser.Todos.Nodes {
			if n.TargetEntity.State == "opened" {
				repos = append(repos, n.TargetEntity.Project.FullPath)
			}
		}
	}
	return repos, nil
}

// Discover returns the sorted full paths of repos with an open MR that username authored, is assigned to or reviews, or that has a pending to-do of username (DISC-1).
func (c Client) Discover(ctx context.Context, username string) ([]string, error) {
	var repos []string
	for _, conn := range discoveryConnections {
		out, err := c.glab(ctx, "api", "graphql", "--paginate", "--output", "ndjson",
			"-f", "query="+fmt.Sprintf(discoveryQuery, conn), "-f", "username="+username)
		if err != nil {
			return nil, err
		}
		pages, err := decodeAll[discoveryPage](out)
		if err != nil {
			return nil, fmt.Errorf("parse GraphQL response: %w", err)
		}
		for _, p := range pages {
			if len(p.Errors) > 0 {
				return nil, fmt.Errorf("discover %s: %s", conn, p.Errors[0].Message)
			}
			for _, n := range p.Data.User[conn].Nodes {
				repos = append(repos, n.Project.FullPath)
			}
		}
	}
	// To-dos only add repos; older GitLab schemas lack the query, so its failure must not lose the rest.
	todo, err := c.todoRepos(ctx, username)
	if err != nil {
		slog.Warn("discover repos of to-dos", "err", err)
	}
	repos = append(repos, todo...)
	slices.Sort(repos)
	return slices.Compact(repos), nil
}

// Host returns glab's default host, e.g. "gitlab.com".
func (c Client) Host(ctx context.Context) (string, error) {
	out, err := c.glab(ctx, "config", "get", "host")
	return strings.TrimSpace(string(out)), err
}
