package gitlab

import (
	"errors"
	"slices"
	"time"
)

// mrQuery is paged by glab via $endCursor. It asks for comments only, as one flat list per MR: the
// discussions connection is several times slower and counts system notes against its page size.
// Pages above ~20 MRs timed out on large projects with discussions; larger pages are untried since.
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
        notes(filter: ONLY_COMMENTS, first: 100) {
          pageInfo { hasNextPage }
          nodes {
            system body created_at: createdAt author { username }
            discussion { id resolvable resolved }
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
	Notes               noteConn
}

type noteConn struct {
	PageInfo pageInfo
	Nodes    []struct {
		note
		Discussion struct {
			ID         string
			Resolvable bool
			Resolved   bool
		}
	}
}

// complete groups the notes into their discussions, or returns false if more notes exist than were fetched.
func (nc noteConn) complete() ([]discussion, bool) {
	if nc.PageInfo.HasNextPage {
		return nil, false
	}
	var ds []discussion
	index := map[string]int{}
	for _, n := range nc.Nodes {
		i, ok := index[n.Discussion.ID]
		if !ok {
			i = len(ds)
			index[n.Discussion.ID] = i
			ds = append(ds, discussion{Resolvable: n.Discussion.Resolvable, Resolved: n.Discussion.Resolved})
		}
		ds[i].Notes = append(ds[i].Notes, n.note)
	}
	for i := range ds {
		// awaiting_reply_from reads the last comment, so order them whatever GitLab sent.
		slices.SortStableFunc(ds[i].Notes, func(a, b note) int { return a.CreatedAt.Compare(b.CreatedAt) })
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

// discussion is the REST shape, also the common form the GraphQL notes are grouped into.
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
