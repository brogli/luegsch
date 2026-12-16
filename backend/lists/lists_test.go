package lists

import (
	"slices"
	"testing"
	"time"

	"luegsch/config"
	"luegsch/gitlab"
)

func thread(resolved bool, authors ...string) gitlab.Thread {
	t := gitlab.Thread{Resolvable: true, Resolved: resolved}
	for _, a := range authors {
		t.Comments = append(t.Comments, gitlab.Comment{Author: a})
	}
	return t
}

func TestCOND_Matches(t *testing.T) {
	mr := gitlab.MergeRequest{
		Author: "alice", Reviewers: []string{"bob"}, ApprovedBy: []string{"carol", "dan"}, Draft: true, RequestedChangesBy: []string{"bob"}, Mergeable: true,
		Threads: []gitlab.Thread{thread(false, "bob", "alice"), thread(true, "carol", "dan")},
	}
	empty := gitlab.MergeRequest{Author: "zed", Threads: []gitlab.Thread{{Resolvable: false, Comments: []gitlab.Comment{{Author: "x"}}}}}
	c := func(fact, user string, count int, neg bool) config.Condition {
		return config.Condition{Fact: fact, User: user, Count: count, Negated: neg}
	}
	tests := []struct {
		name string
		cond config.Condition
		mr   gitlab.MergeRequest
		want bool
	}{
		{"COND-2 author", c("author", "alice", 0, false), mr, true},
		{"author other", c("author", "bob", 0, false), mr, false},
		{"author me", c("author", "me", 0, false), mr, true},
		{"author anybody", c("author", "anybody", 0, false), mr, true},
		{"reviewer", c("reviewer", "bob", 0, false), mr, true},
		{"reviewer other", c("reviewer", "alice", 0, false), mr, false},
		{"COND-3 reviewer anybody", c("reviewer", "anybody", 0, false), mr, true},
		{"COND-3 reviewer anybody none", c("reviewer", "anybody", 0, false), empty, false},
		{"approved_by", c("approved_by", "dan", 0, false), mr, true},
		{"approved_by anybody none", c("approved_by", "anybody", 0, false), empty, false},
		{"approvals_at_least 2", c("approvals_at_least", "", 2, false), mr, true},
		{"approvals_at_least 3", c("approvals_at_least", "", 3, false), mr, false},
		{"has_unresolved_thread", c("has_unresolved_thread", "", 0, false), mr, true},
		{"has_unresolved_thread none", c("has_unresolved_thread", "", 0, false), empty, false},
		{"draft", c("draft", "", 0, false), mr, true},
		{"draft not", c("draft", "", 0, false), empty, false},
		{"awaiting_reply_from bob (alice replied)", c("awaiting_reply_from", "bob", 0, false), mr, true},
		{"awaiting_reply_from alice (last author)", c("awaiting_reply_from", "alice", 0, false), mr, false},
		{"awaiting_reply_from anybody", c("awaiting_reply_from", "anybody", 0, false), mr, true},
		{"awaiting_reply_from anybody none", c("awaiting_reply_from", "anybody", 0, false), empty, false},
		{"requested_changes_by", c("requested_changes_by", "bob", 0, false), mr, true},
		{"requested_changes_by other", c("requested_changes_by", "carol", 0, false), mr, false},
		{"COND-3 requested_changes_by me", c("requested_changes_by", "me", 0, false), mr, false},
		{"COND-3 requested_changes_by anybody", c("requested_changes_by", "anybody", 0, false), mr, true},
		{"COND-3 requested_changes_by anybody none", c("requested_changes_by", "anybody", 0, false), empty, false},
		{"mergeable", c("mergeable", "", 0, false), mr, true},
		{"mergeable not", c("mergeable", "", 0, false), empty, false},
		{"negation", c("draft", "", 0, true), mr, false},
		{"negation anybody", c("reviewer", "anybody", 0, true), empty, true},
		{"unknown fact", c("nope", "", 0, false), mr, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Matches(tc.cond, tc.mr, "alice"); got != tc.want {
				t.Errorf("got %v", got)
			}
		})
	}
}

func TestCOND_AwaitingReplyFrom(t *testing.T) {
	// alice commented, bob replied last: alice awaits reply.
	mr := gitlab.MergeRequest{Threads: []gitlab.Thread{thread(false, "alice", "bob")}}
	cond := config.Condition{Fact: "awaiting_reply_from", User: "me"}
	if !Matches(cond, mr, "alice") {
		t.Error("alice should await reply")
	}
	if Matches(cond, mr, "bob") {
		t.Error("bob last commented")
	}
	if Matches(cond, mr, "carol") {
		t.Error("carol never commented")
	}
	mr.Threads[0].Resolved = true
	if Matches(cond, mr, "alice") {
		t.Error("resolved thread")
	}
}

func TestCOND_SpecExamplesAndDefaultLists(t *testing.T) {
	now := time.Now()
	mrs := []gitlab.MergeRequest{
		{IID: 1, Author: "x", Reviewers: []string{"alice"}, ApprovedBy: []string{"a", "b"}, UpdatedAt: now.Add(-3 * time.Hour)},
		{IID: 2, Author: "alice", UpdatedAt: now},
		{IID: 3, Author: "alice", Reviewers: []string{"bob"}, Threads: []gitlab.Thread{thread(false, "bob", "alice")}, UpdatedAt: now.Add(-time.Hour)},
		{IID: 4, Author: "x", Reviewers: []string{"alice"}, ApprovedBy: []string{"alice"}, UpdatedAt: now},
		{IID: 5, Author: "x", Reviewers: []string{"alice"}, Threads: []gitlab.Thread{thread(false, "alice", "x")}, UpdatedAt: now.Add(-2 * time.Hour)},
	}
	conds := func(cs ...config.Condition) config.List { return config.List{Groups: []config.Group{{Conditions: cs}}} }
	ids := func(l config.List) []int {
		var out []int
		for _, mr := range Evaluate(l, mrs, "alice") {
			out = append(out, mr.IID)
		}
		return out
	}
	eq := func(got []int, want ...int) {
		t.Helper()
		if len(got) != len(want) {
			t.Fatalf("got %v want %v", got, want)
		}
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("got %v want %v", got, want)
			}
		}
	}
	// spec examples
	eq(ids(conds(config.Condition{Fact: "reviewer", User: "alice"}, config.Condition{Fact: "approvals_at_least", Count: 2})), 1)
	eq(ids(conds(config.Condition{Fact: "author", User: "alice"}, config.Condition{Fact: "reviewer", User: "anybody", Negated: true})), 2)
	eq(ids(conds(config.Condition{Fact: "awaiting_reply_from", User: "alice"})), 5) // MR-5 order irrelevant: single hit
	// default lists (MR-12), newest first (MR-5)
	d := config.Default().Lists
	eq(ids(d[0]), 5, 1)
	eq(ids(d[1]), 5)
	eq(ids(d[2]), 3)
	eq(ids(conds()), 2, 4, 3, 5, 1)
}

// COND-1: a list matches an MR if any group matches all its conditions; an empty group matches everything.
func TestCOND1_OrAcrossGroups(t *testing.T) {
	mrs := []gitlab.MergeRequest{
		{IID: 1, Author: "alice", Draft: true},
		{IID: 2, Author: "alice"},
		{IID: 3, Author: "bob", Reviewers: []string{"alice"}},
		{IID: 4, Author: "bob"},
	}
	grp := func(cs ...config.Condition) config.Group { return config.Group{Conditions: cs} }
	ids := func(gs ...config.Group) (out []int) {
		for _, mr := range Evaluate(config.List{Groups: gs}, mrs, "alice") {
			out = append(out, mr.IID)
		}
		slices.Sort(out)
		return
	}
	drafts := grp(config.Condition{Fact: "author", User: "me"}, config.Condition{Fact: "draft"})
	reviews := grp(config.Condition{Fact: "reviewer", User: "me"})
	if got := ids(drafts, reviews); !slices.Equal(got, []int{1, 3}) {
		t.Errorf("OR of groups = %v", got)
	}
	if got := ids(drafts, grp()); !slices.Equal(got, []int{1, 2, 3, 4}) {
		t.Errorf("empty group = %v", got)
	}
}

// COND-2, COND-3: mentioned.
func TestCOND_Mentioned(t *testing.T) {
	at := func(m int) time.Time { return time.Date(2026, 12, 16, 10, m, 0, 0, time.UTC) }
	ping := gitlab.Comment{Author: "bob", At: at(1), Mentions: []string{"alice"}}
	thread := func(resolvable, resolved bool, cs ...gitlab.Comment) gitlab.Thread {
		return gitlab.Thread{Resolvable: resolvable, Resolved: resolved, Comments: cs}
	}
	reply := func(m int) gitlab.Thread { return thread(false, false, gitlab.Comment{Author: "alice", At: at(m)}) }
	tests := []struct {
		name    string
		threads []gitlab.Thread
		user    string
		want    bool
	}{
		{"unresolved thread", []gitlab.Thread{thread(true, false, ping)}, "alice", true},
		{"plain comment", []gitlab.Thread{thread(false, false, ping)}, "alice", true},
		{"anybody", []gitlab.Thread{thread(false, false, ping)}, "anybody", true},
		{"other user", []gitlab.Thread{thread(false, false, ping)}, "carol", false},
		{"resolved thread", []gitlab.Thread{thread(true, true, ping)}, "alice", false},
		{"commented on the MR since", []gitlab.Thread{thread(false, false, ping), reply(2)}, "alice", false},
		{"commented only before", []gitlab.Thread{reply(0), thread(false, false, ping)}, "alice", true},
		{"anybody, mentioned user commented since", []gitlab.Thread{thread(false, false, ping), reply(2)}, "anybody", false},
		{"case-insensitive", []gitlab.Thread{thread(false, false, gitlab.Comment{Author: "bob", At: at(1), Mentions: []string{"Alice"}})}, "alice", true},
		{"self-mention", []gitlab.Thread{thread(false, false, gitlab.Comment{Author: "alice", At: at(1), Mentions: []string{"alice"}})}, "alice", false},
		{"no mention", []gitlab.Thread{thread(false, false, gitlab.Comment{Author: "bob", At: at(1)})}, "anybody", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mr := gitlab.MergeRequest{Threads: tc.threads}
			if got := Matches(config.Condition{Fact: config.Mentioned, User: tc.user}, mr, "x"); got != tc.want {
				t.Errorf("got %v", got)
			}
		})
	}
}
