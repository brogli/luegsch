// Package poller keeps the in-memory MR snapshot (ARCH-4) fresh by polling repos one at a time.
package poller

import (
	"context"
	"slices"
	"sync"
	"time"

	"luegsch/gitlab"
)

type Fetch func(ctx context.Context, repo string) ([]gitlab.MergeRequest, error)

type Discover func(ctx context.Context) ([]string, error)

const discoveryInterval = 10 * time.Minute // DISC-2

type Source string

const (
	Manual     Source = "manual"
	Discovered Source = "discovered"
)

// Event is the latest thing the poller did (MR-8). Repo is "" for discovery.
type Event struct {
	Kind string // "discovering", "polling" or "polled"
	Repo string
	At   time.Time
}

type RepoStatus struct {
	Name        string
	Source      Source
	LastUpdated time.Time // zero: no successful poll yet
	Err         error     // last poll's error, nil after a success
}

// Polled reports whether the repo was polled at least once, successfully or not (MR-7).
func (s RepoStatus) Polled() bool { return !s.LastUpdated.IsZero() || s.Err != nil }

type Poller struct {
	fetch    Fetch
	discover Discover // nil: no discovery
	wake     chan struct{}

	mu           sync.Mutex
	manual       []string
	discovered   []string // last successful discovery (DISC-4)
	discoveryErr error
	event        *Event
	repos        []string // polled repos: manual, then discovered (DISC-3)
	interval     time.Duration
	state        map[string]*repoState
	polls        int
}

type repoState struct {
	mrs    []gitlab.MergeRequest
	status RepoStatus
	poll   int // number of the repo's last poll; 0: never polled
}

func New(fetch Fetch, discover Discover, manual []string, interval time.Duration) *Poller {
	p := &Poller{fetch: fetch, discover: discover, wake: make(chan struct{}, 1), state: map[string]*repoState{}}
	p.Reconfigure(manual, interval)
	return p
}

// Run discovers (DISC-2), then polls until ctx is done.
func (p *Poller) Run(ctx context.Context) {
	if p.discover != nil {
		p.runDiscovery(ctx)
		go p.discoverEvery(ctx)
	}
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
		p.setEvent("polling", repo)
		mrs, err := p.fetch(ctx, repo)
		if ctx.Err() != nil {
			return
		}
		p.store(repo, mrs, err)
	}
}

func (p *Poller) discoverEvery(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(discoveryInterval):
			p.runDiscovery(ctx)
		}
	}
}

func (p *Poller) runDiscovery(ctx context.Context) {
	p.setEvent("discovering", "")
	repos, err := p.discover(ctx)
	if ctx.Err() != nil {
		return
	}
	p.mu.Lock()
	p.discoveryErr = err
	if err == nil {
		p.discovered = repos
	}
	p.rebuild()
	p.mu.Unlock()
	p.poke()
}

func (p *Poller) setEvent(kind, repo string) {
	p.mu.Lock()
	p.event = &Event{Kind: kind, Repo: repo, At: time.Now()}
	p.mu.Unlock()
}

// Reconfigure applies new settings right away (CFG-4). New repos are polled before all others.
func (p *Poller) Reconfigure(manual []string, interval time.Duration) {
	p.mu.Lock()
	p.manual, p.interval = manual, interval
	p.rebuild()
	p.mu.Unlock()
	p.poke()
}

// rebuild recomputes the polled repos; repos that drop out leave the snapshot (DISC-3). Caller holds mu.
func (p *Poller) rebuild() {
	p.repos = slices.Clone(p.manual)
	for _, r := range p.discovered {
		if !slices.Contains(p.repos, r) {
			p.repos = append(p.repos, r)
		}
	}
	state := make(map[string]*repoState, len(p.repos))
	for _, r := range p.repos {
		s, ok := p.state[r]
		if !ok {
			s = &repoState{status: RepoStatus{Name: r}}
		}
		s.status.Source = Discovered
		if slices.Contains(p.manual, r) {
			s.status.Source = Manual
		}
		state[r] = s
	}
	p.state = state
}

func (p *Poller) poke() {
	select {
	case p.wake <- struct{}{}:
	default:
	}
}

// Status returns the latest event (nil before the first) and the last discovery's error (DISC-4).
func (p *Poller) Status() (*Event, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.event, p.discoveryErr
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
	p.event = &Event{Kind: "polled", Repo: repo, At: time.Now()}
	s.poll = p.polls
	s.status.Err = err
	if err == nil {
		s.mrs = mrs
		s.status.LastUpdated = time.Now()
	}
}
