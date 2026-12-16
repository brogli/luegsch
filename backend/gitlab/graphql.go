package gitlab

import (
	"errors"
	"time"
)

// mrQuery is paged by glab via $endCursor. Pages above ~20 MRs time out on large projects.
const mrQuery = `query($path: ID!, $endCursor: String) {
  project(fullPath: $path) {
    mergeRequests(state: opened, first: 20, after: $endCursor) {
      pageInfo { hasNextPage endCursor }
      nodes {
        iid title webUrl draft updatedAt detailedMergeStatus
        author { username }
        reviewers(first: 100) { nodes { username mergeRequestInteraction { reviewState } } }
        approvedBy(first: 100) { nodes { username } }
        headPipeline { status }
        discussions(first: 100) {
          pageInfo { hasNextPage }
          nodes {
            resolvable resolved
            notes(first: 100) {
              pageInfo { hasNextPage }
              nodes { system body created_at: createdAt author { username } }
            }
          }
        }
      }
    }
  }
}`

type mrPage struct {
	Data struct {
		Project *struct {
			MergeRequests struct{ Nodes []mrNode }
		}
	}
	Errors []struct{ Message string }
}

func (p mrPage) err() error {
	var errs []error
	for _, e := range p.Errors {
		errs = append(errs, errors.New(e.Message))
	}
	return errors.Join(errs...)
}

type mrNode struct {
	IID                 string
	Title               string
	WebURL              string
	Draft               bool
	UpdatedAt           time.Time
	Author              user
	DetailedMergeStatus string
	Reviewers           reviewers
	ApprovedBy          users
	HeadPipeline        struct{ Status string }
	Discussions         discussionConn
}

type discussionConn struct {
	PageInfo pageInfo
	Nodes    []struct {
		Resolvable bool
		Resolved   bool
		Notes      struct {
			PageInfo pageInfo
			Nodes    []note
		}
	}
}

// complete returns the discussions, or false if more discussions or notes exist than were fetched.
func (dc discussionConn) complete() ([]discussion, bool) {
	if dc.PageInfo.HasNextPage {
		return nil, false
	}
	ds := make([]discussion, len(dc.Nodes))
	for i, d := range dc.Nodes {
		if d.Notes.PageInfo.HasNextPage {
			return nil, false
		}
		ds[i] = discussion{Resolvable: d.Resolvable, Resolved: d.Resolved, Notes: d.Notes.Nodes}
	}
	return ds, true
}

type pageInfo struct{ HasNextPage bool }

type user struct{ Username string }

type reviewers struct {
	Nodes []struct {
		Username                string
		MergeRequestInteraction struct{ ReviewState string }
	}
}

func (r reviewers) usernames() []string {
	var names []string
	for _, n := range r.Nodes {
		names = append(names, n.Username)
	}
	return names
}

// requestingChanges returns the reviewers whose current review requests changes.
func (r reviewers) requestingChanges() []string {
	var names []string
	for _, n := range r.Nodes {
		if n.MergeRequestInteraction.ReviewState == "REQUESTED_CHANGES" {
			names = append(names, n.Username)
		}
	}
	return names
}

type users struct{ Nodes []user }

func (u users) usernames() []string {
	var names []string
	for _, n := range u.Nodes {
		names = append(names, n.Username)
	}
	return names
}

// discussion is the REST shape, also used as the common form of GraphQL discussions.
type discussion struct {
	Resolvable bool
	Resolved   bool
	Notes      []note
}

type note struct {
	System    bool
	Body      string
	CreatedAt time.Time `json:"created_at"` // REST name; the GraphQL query aliases createdAt to it
	Author    user
}
