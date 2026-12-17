// Package poller keeps the in-memory MR snapshot (ARCH-4) fresh by polling repos one at a time.
package poller

import (
	"context"
	"reflect"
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

type EventKind string

const (
	Discovering EventKind = "discovering"
	Polling     EventKind = "polling"
	Polled      EventKind = "polled"
)

// Event is the latest thing the poller did (MR-8). Repo is "" for discovery.
type Event struct {
	Kind EventKind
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
	fetch      Fetch
	discover   Discover // nil: no discovery
	changed    func()   // called after every change of the snapshot (REF-2); nil: nobody listens
	wake       chan struct{}
	rediscover chan struct{}

	mu           sync.Mutex
	manual       []string
	discovered   []string // last successful discovery (DISC-4)
	discoveryErr error
	event        *Event
	repos        []string // polled repos: manual, then discovered (DISC-3)
	interval     time.Duration
	state        map[string]*repoState
	polls        int
	revision     int // grows whenever the MRs may have changed (REF-3)
}

type repoState struct {
	mrs    []gitlab.MergeRequest
	status RepoStatus
	poll   int // number of the repo's last poll; 0: never polled
}

func New(fetch Fetch, discover Discover, changed func(), manual []string, interval time.Duration) *Poller {
	p := &Poller{fetch: fetch, discover: discover, changed: changed, wake: make(chan struct{}, 1), rediscover: make(chan struct{}, 1), state: map[string]*repoState{}}
	p.configure(manual, interval)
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
		p.setEvent(Polling, repo)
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
		case <-p.rediscover:
			p.runDiscovery(ctx)
		}
	}
}

func (p *Poller) runDiscovery(ctx context.Context) {
	p.mu.Lock()
	before := p.event
	p.setEventLocked(Discovering, "")
	discovering := p.event
	p.mu.Unlock()
	p.notify()
	repos, err := p.discover(ctx)
	if ctx.Err() != nil {
		return
	}
	p.mu.Lock()
	if p.event == discovering { // nothing newer happened meanwhile (MR-8)
		p.event = before
	}
	p.discoveryErr = err
	if err == nil {
		p.discovered = repos
	}
	p.rebuild()
	p.mu.Unlock()
	p.notify()
	p.poke()
}

func (p *Poller) setEvent(kind EventKind, repo string) {
	p.mu.Lock()
	p.setEventLocked(kind, repo)
	p.mu.Unlock()
	p.notify()
}

// notify reports a change of the snapshot. Never call it holding mu.
func (p *Poller) notify() {
	if p.changed != nil {
		p.changed()
	}
}

func (p *Poller) setEventLocked(kind EventKind, repo string) {
	p.event = &Event{Kind: kind, Repo: repo, At: time.Now()}
}

// Reconfigure applies new settings right away (CFG-4). New repos are polled before all others.
func (p *Poller) Reconfigure(manual []string, interval time.Duration) {
	p.configure(manual, interval)
	p.notify()
}

func (p *Poller) configure(manual []string, interval time.Duration) {
	p.mu.Lock()
	p.manual, p.interval = manual, interval
	p.rebuild()
	p.mu.Unlock()
	p.poke()
}

// rebuild recomputes the polled repos; repos that drop out leave the snapshot (DISC-3). Caller holds mu.
func (p *Poller) rebuild() {
	manual := make(map[string]bool, len(p.manual))
	for _, r := range p.manual {
		manual[r] = true
	}
	repos := slices.Clone(p.manual)
	for _, r := range p.discovered {
		if !manual[r] {
			repos = append(repos, r)
		}
	}
	if !slices.Equal(repos, p.repos) {
		p.revision++ // a repo, and with it its MRs, may have left
	}
	p.repos = repos
	state := make(map[string]*repoState, len(p.repos))
	for _, r := range p.repos {
		s, ok := p.state[r]
		if !ok {
			s = &repoState{status: RepoStatus{Name: r}}
		}
		s.status.Source = Discovered
		if manual[r] {
			s.status.Source = Manual
		}
		state[r] = s
	}
	p.state = state
}

// Rediscover runs a discovery now instead of at the next interval (DISC-2). Never blocks.
func (p *Poller) Rediscover() {
	select {
	case p.rediscover <- struct{}{}:
	default:
	}
}

func (p *Poller) poke() {
	select {
	case p.wake <- struct{}{}:
	default:
	}
}

// Snapshot is one consistent view of the poller.
type Snapshot struct {
	MRs          []gitlab.MergeRequest
	Statuses     []RepoStatus // in configured repo order
	Event        *Event       // latest event, nil before the first
	DiscoveryErr error        // last discovery's error (DISC-4)
	Revision     int          // grows whenever MRs may have changed (REF-3)
}

func (p *Poller) Snapshot() Snapshot {
	p.mu.Lock()
	defer p.mu.Unlock()
	snap := Snapshot{Statuses: make([]RepoStatus, 0, len(p.repos)), Event: p.event, DiscoveryErr: p.discoveryErr, Revision: p.revision}
	for _, r := range p.repos {
		s := p.state[r]
		snap.MRs = append(snap.MRs, s.mrs...)
		snap.Statuses = append(snap.Statuses, s.status)
	}
	return snap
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
	defer p.notify() // deferred first, so it runs after the unlock
	p.mu.Lock()
	defer p.mu.Unlock()
	s, ok := p.state[repo]
	if !ok {
		return // removed while polling
	}
	p.polls++
	p.setEventLocked(Polled, repo)
	s.poll = p.polls
	s.status.Err = err
	if err == nil {
		if !reflect.DeepEqual(s.mrs, mrs) {
			p.revision++
		}
		s.mrs = mrs
		s.status.LastUpdated = time.Now()
	}
}
