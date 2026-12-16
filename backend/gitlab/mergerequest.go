package gitlab

import "time"

// MergeRequest holds what the list conditions and the dashboard row need.
type MergeRequest struct {
	Repo           string
	IID            int
	Title          string
	WebURL         string
	Draft          bool
	Author         string
	Reviewers      []string
	ApprovedBy     []string
	PipelineStatus string // empty without a pipeline
	UpdatedAt      time.Time
	Threads        []Thread
}

// Thread is a discussion. Notes holds comments only; system notes are dropped (COND-4).
type Thread struct {
	Resolvable bool
	Resolved   bool
	Notes      []Note
}

type Note struct {
	Author string
}

func (t Thread) Unresolved() bool { return t.Resolvable && !t.Resolved }
