package gitlab

import "time"

// MergeRequest holds what the list conditions and the dashboard row need.
type MergeRequest struct {
	Repo               string
	IID                int
	Title              string
	WebURL             string
	Draft              bool
	Author             string
	Reviewers          []string
	ApprovedBy         []string
	RequestedChangesBy []string
	Mergeable          bool
	PipelineStatus     string // empty without a pipeline
	UpdatedAt          time.Time
	Threads            []Thread
}

// Thread holds comments only; system notes are dropped (COND-4).
type Thread struct {
	Resolvable bool
	Resolved   bool
	Comments   []Comment
}

type Comment struct {
	Author   string
	At       time.Time
	Mentions []string // usernames @-mentioned in the body
}

func (t Thread) Unresolved() bool { return t.Resolvable && !t.Resolved }
