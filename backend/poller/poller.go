// Package poller keeps the in-memory MR snapshot (ARCH-4) fresh by polling repos one at a time.
package poller

import (
	"context"
	"sync"
	"time"

	"luegsch/gitlab"
)

type Fetch func(ctx context.Context, repo string) ([]gitlab.MergeRequest, error)

type RepoStatus struct {
	Name        string
	LastUpdated time.Time // zero: no successful poll yet
	Err         error     // last poll's error, nil after a success
}

// Polled reports whether the repo was polled at least once, successfully or not (MR-7).
func (s RepoStatus) Polled() bool { return !s.LastUpdated.IsZero() || s.Err != nil }

type Poller struct {
	fetch Fetch
	wake  chan struct{}

	mu       sync.Mutex
	repos    []string
	interval time.Duration
	state    map[string]*repoState
	polls    int
}

type repoState struct {
	mrs    []gitlab.MergeRequest
	status RepoStatus
	poll   int // number of the repo's last poll; 0: never polled
}

func New(fetch Fetch, repos []string, interval time.Duration) *Poller {
	p := &Poller{fetch: fetch, wake: make(chan struct{}, 1), state: map[string]*repoState{}}
	p.Reconfigure(repos, interval)
	return p
}

// Run polls until ctx is done.
func (p *Poller) Run(ctx context.Context) {
	var lastStart time.Time
	for {
		repo, wait := p.next(lastStart)
		if repo == "" || wait > 0 {
			if !p.sleep(ctx, wait) {
				return
			}
			continue
		}
		lastStart = time.Now()
		mrs, err := p.fetch(ctx, repo)
		if ctx.Err() != nil {
			return
		}
		p.store(repo, mrs, err)
	}
}

// Reconfigure applies new settings right away (CFG-4). New repos are polled before all others.
func (p *Poller) Reconfigure(repos []string, interval time.Duration) {
	p.mu.Lock()
	state := make(map[string]*repoState, len(repos))
	for _, r := range repos {
		if s, ok := p.state[r]; ok {
			state[r] = s
		} else {
			state[r] = &repoState{status: RepoStatus{Name: r}}
		}
	}
	p.repos, p.interval, p.state = repos, interval, state
	p.mu.Unlock()

	select {
	case p.wake <- struct{}{}:
	default:
	}
}

// Snapshot returns all MRs and the statuses in configured repo order.
func (p *Poller) Snapshot() ([]gitlab.MergeRequest, []RepoStatus) {
	p.mu.Lock()
	defer p.mu.Unlock()
	var mrs []gitlab.MergeRequest
	statuses := make([]RepoStatus, 0, len(p.repos))
	for _, r := range p.repos {
		s := p.state[r]
		mrs = append(mrs, s.mrs...)
		statuses = append(statuses, s.status)
	}
	return mrs, statuses
}

// next picks the repo polled longest ago and how long to wait for its slot (POLL-2).
// Never-polled repos go right away (POLL-5). Returns "" with no repos.
func (p *Poller) next(lastStart time.Time) (string, time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()
	var pick *repoState
	for _, r := range p.repos {
		if s := p.state[r]; pick == nil || s.poll < pick.poll {
			pick = s
		}
	}
	switch {
	case pick == nil:
		return "", 0
	case pick.poll == 0:
		return pick.status.Name, 0
	}
	slot := p.interval / time.Duration(len(p.repos))
	return pick.status.Name, time.Until(lastStart.Add(slot))
}

// sleep waits for d (forever if d <= 0) or a Reconfigure. Returns false once ctx is done.
func (p *Poller) sleep(ctx context.Context, d time.Duration) bool {
	var timer <-chan time.Time
	if d > 0 {
		timer = time.After(d)
	}
	select {
	case <-ctx.Done():
		return false
	case <-p.wake:
	case <-timer:
	}
	return true
}

// store records a poll result. A failure keeps the last good MRs (ERR-2).
func (p *Poller) store(repo string, mrs []gitlab.MergeRequest, err error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	s, ok := p.state[repo]
	if !ok {
		return // removed while polling
	}
	p.polls++
	s.poll = p.polls
	s.status.Err = err
	if err == nil {
		s.mrs = mrs
		s.status.LastUpdated = time.Now()
	}
}
