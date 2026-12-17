package server

import (
	"luegsch/config"
	"luegsch/gitlab"
	"luegsch/oas"
	"luegsch/poller"
)

func apiConfig(c config.Config, revision int) oas.Config {
	out := oas.Config{Username: c.Username, PollingIntervalSeconds: c.PollingIntervalSeconds, Repos: c.Repos, Revision: oas.NewOptInt(revision)}
	for _, l := range c.Lists {
		al := oas.List{Name: l.Name}
		for _, g := range l.Groups {
			ag := oas.ConditionGroup{Conditions: []oas.Condition{}}
			for _, cond := range g.Conditions {
				ag.Conditions = append(ag.Conditions, apiCondition(cond))
			}
			al.Groups = append(al.Groups, ag)
		}
		out.Lists = append(out.Lists, al)
	}
	return out
}

func apiCondition(c config.Condition) oas.Condition {
	ac := oas.Condition{Fact: oas.ConditionFact(c.Fact), Negated: c.Negated}
	if c.User != "" {
		ac.User = oas.NewOptString(c.User)
	}
	if c.Fact == config.ApprovalsAtLeast {
		ac.Count = oas.NewOptInt(c.Count)
	}
	return ac
}

// withEditable returns c with the settings editable in the app replaced by req's (CFG-6).
func withEditable(c config.Config, req *oas.Config) config.Config {
	c.Username = req.Username
	c.PollingIntervalSeconds = req.PollingIntervalSeconds
	c.Repos = req.Repos
	c.Lists = nil
	for _, al := range req.Lists {
		l := config.List{Name: al.Name}
		for _, ag := range al.Groups {
			var g config.Group
			for _, ac := range ag.Conditions {
				g.Conditions = append(g.Conditions, config.Condition{
					Fact:    string(ac.Fact),
					Negated: ac.Negated,
					User:    ac.User.Or(""),
					Count:   ac.Count.Or(0),
				})
			}
			l.Groups = append(l.Groups, g)
		}
		c.Lists = append(c.Lists, l)
	}
	return c
}

// dashboardStatus is the dashboard without its lists.
func dashboardStatus(snap poller.Snapshot, st state) oas.DashboardStatus {
	d := oas.DashboardStatus{
		Revision:       snap.Revision + st.revision, // both only grow, so their sum changes when either does
		ConfigRevision: st.configRevision,
		GlabError:      oas.NilString{Null: true},
		DiscoveryError: oas.NilString{Null: true},
		Status:         oas.NilStatusEvent{Null: true},
	}
	if st.glabErr != nil {
		d.GlabError = oas.NewNilString(st.glabErr.Error())
	}
	if snap.DiscoveryErr != nil {
		d.DiscoveryError = oas.NewNilString(snap.DiscoveryErr.Error())
	}
	if snap.Event != nil {
		d.Status = oas.NewNilStatusEvent(statusEvent(*snap.Event))
	}
	for _, rs := range snap.Statuses {
		d.Repos = append(d.Repos, repoStatus(rs))
	}
	return d
}

func repoStatus(s poller.RepoStatus) oas.RepoStatus {
	out := oas.RepoStatus{Name: s.Name, Source: oas.RepoStatusSource(s.Source), LastUpdated: oas.NilDateTime{Null: true}, Error: oas.NilString{Null: true}}
	if !s.LastUpdated.IsZero() {
		out.LastUpdated = oas.NewNilDateTime(s.LastUpdated)
	}
	if s.Err != nil {
		out.Error = oas.NewNilString(s.Err.Error())
	}
	return out
}

func mergeRequests(mrs []gitlab.MergeRequest) []oas.MergeRequest {
	out := make([]oas.MergeRequest, 0, len(mrs))
	for _, mr := range mrs {
		pipeline := oas.NilString{Null: true}
		if mr.PipelineStatus != "" {
			pipeline = oas.NewNilString(mr.PipelineStatus)
		}
		out = append(out, oas.MergeRequest{
			Repo:              mr.Repo,
			Iid:               mr.IID,
			Title:             mr.Title,
			WebUrl:            mr.WebURL,
			Draft:             mr.Draft,
			Author:            mr.Author,
			Reviewers:         mr.Reviewers,
			Approvals:         len(mr.ApprovedBy),
			UnresolvedThreads: count(mr.Threads, gitlab.Thread.Unresolved),
			PipelineStatus:    pipeline,
			UpdatedAt:         mr.UpdatedAt,
		})
	}
	return out
}

func count[T any](s []T, f func(T) bool) int {
	n := 0
	for _, v := range s {
		if f(v) {
			n++
		}
	}
	return n
}

func statusEvent(e poller.Event) oas.StatusEvent {
	out := oas.StatusEvent{Kind: oas.StatusEventKind(e.Kind), Repo: oas.NilString{Null: true}, At: e.At}
	if e.Repo != "" {
		out.Repo = oas.NewNilString(e.Repo)
	}
	return out
}
