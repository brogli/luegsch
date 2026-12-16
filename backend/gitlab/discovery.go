package gitlab

import (
	"context"
	"fmt"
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

// Discover returns the sorted full paths of repos with an open MR that username authored, is assigned to or reviews (DISC-1).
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
	slices.Sort(repos)
	return slices.Compact(repos), nil
}

// Host returns glab's default host, e.g. "gitlab.com".
func (c Client) Host(ctx context.Context) (string, error) {
	out, err := c.glab(ctx, "config", "get", "host")
	return strings.TrimSpace(string(out)), err
}
