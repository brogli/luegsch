// Package lists evaluates list conditions (COND table) against merge requests.
package lists

import (
	"slices"

	"luegsch/config"
	"luegsch/gitlab"
)

const anybody = "anybody"

// Matches reports whether mr satisfies c. me is the resolved username for "me".
func Matches(c config.Condition, mr gitlab.MergeRequest, me string) bool {
	return fact(c, mr, me) != c.Negated
}

func fact(c config.Condition, mr gitlab.MergeRequest, me string) bool {
	u := c.User
	if u == "me" {
		u = me
	}
	switch c.Fact {
	case config.Author:
		return u == anybody || mr.Author == u
	case config.Reviewer:
		return inUsers(mr.Reviewers, u)
	case config.ApprovedBy:
		return inUsers(mr.ApprovedBy, u)
	case config.RequestedChangesBy:
		return inUsers(mr.RequestedChangesBy, u)
	case config.Mergeable:
		return mr.Mergeable
	case config.ApprovalsAtLeast:
		return len(mr.ApprovedBy) >= c.Count
	case config.HasUnresolvedThread:
		return slices.ContainsFunc(mr.Threads, gitlab.Thread.Unresolved)
	case config.AwaitingReplyFrom:
		return slices.ContainsFunc(mr.Threads, func(t gitlab.Thread) bool { return awaitingReply(t, u) })
	case config.Draft:
		return mr.Draft
	}
	return false
}

func inUsers(users []string, u string) bool {
	if u == anybody {
		return len(users) > 0
	}
	return slices.Contains(users, u)
}

// awaitingReply: unresolved, u commented, and the last comment is not by u.
func awaitingReply(t gitlab.Thread, u string) bool {
	if !t.Unresolved() || len(t.Comments) == 0 {
		return false
	}
	last := t.Comments[len(t.Comments)-1].Author
	if u == anybody {
		// Someone other than the last author commented earlier.
		return slices.ContainsFunc(t.Comments, func(c gitlab.Comment) bool { return c.Author != last })
	}
	return last != u && slices.ContainsFunc(t.Comments, func(c gitlab.Comment) bool { return c.Author == u })
}

// Evaluate returns the MRs matching all conditions (COND-1), newest first (MR-5).
func Evaluate(l config.List, mrs []gitlab.MergeRequest, me string) []gitlab.MergeRequest {
	out := []gitlab.MergeRequest{}
	for _, mr := range mrs {
		if !slices.ContainsFunc(l.Conditions, func(c config.Condition) bool { return !Matches(c, mr, me) }) {
			out = append(out, mr)
		}
	}
	slices.SortStableFunc(out, func(a, b gitlab.MergeRequest) int { return b.UpdatedAt.Compare(a.UpdatedAt) })
	return out
}
