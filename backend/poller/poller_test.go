package poller

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"luegsch/gitlab"
)

// fakeGlab records each poll as "repo@seconds" since the test start.
type fakeGlab struct {
	start    time.Time
	duration map[string]time.Duration
	fail     func(repo string, n int) error // n: 1-based poll count of repo

	mu       sync.Mutex
	calls    []string
	count    map[string]int
	inFlight int
}

func newFake() *fakeGlab {
	return &fakeGlab{start: time.Now(), count: map[string]int{}}
}

func (f *fakeGlab) fetch(ctx context.Context, repo string) ([]gitlab.MergeRequest, error) {
	f.mu.Lock()
	f.inFlight++
	if f.inFlight > 1 {
		panic("POLL-6: polls overlap")
	}
	f.count[repo]++
	n := f.count[repo]
	f.calls = append(f.calls, fmt.Sprintf("%s@%d", repo, int(time.Since(f.start).Seconds())))
	f.mu.Unlock()

	time.Sleep(f.duration[repo])

	f.mu.Lock()
	defer f.mu.Unlock()
	f.inFlight--
	if f.fail != nil {
		if err := f.fail(repo, n); err != nil {
			return nil, err
		}
	}
	return []gitlab.MergeRequest{{Repo: repo, IID: n}}, nil
}

func (f *fakeGlab) got() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.calls)
}

// run starts p and returns a stop func that cancels it and waits for Run to return.
func run(p *Poller) (stop func()) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { p.Run(ctx); close(done) }()
	return func() { cancel(); <-done }
}

func assertCalls(t *testing.T, f *fakeGlab, want ...string) {
	t.Helper()
	if got := f.got(); !slices.Equal(got, want) {
		t.Errorf("polls = %v, want %v", got, want)
	}
}

func TestPOLL1_POLL2_POLL5_StartupThenEvenSpacing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newFake()
		stop := run(New(f.fetch, nil, nil, []string{"a", "b", "c"}, 30*time.Second))
		time.Sleep(65 * time.Second)
		stop()
		assertCalls(t, f, "a@0", "b@0", "c@0", "a@10", "b@20", "c@30", "a@40", "b@50", "c@60")
	})
}

func TestPOLL6_POLL4_OverrunDelaysNextPoll(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newFake()
		f.duration = map[string]time.Duration{"a": 15 * time.Second}
		p := New(f.fetch, nil, nil, []string{"a", "b"}, 20*time.Second)
		stop := run(p)

		time.Sleep(5 * time.Second)
		synctest.Wait()
		if st := p.Snapshot().Statuses; st[0].Polled() { // POLL-4: returns while a's poll runs
			t.Errorf("a polled before its fetch finished: %+v", st[0])
		}

		time.Sleep(55 * time.Second)
		stop()
		// slot is 10 s; a's 15 s polls push b past its slot.
		assertCalls(t, f, "a@0", "b@15", "a@25", "b@40", "a@50")
	})
}

func TestERR2_FailureKeepsLastGoodSnapshot(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newFake()
		boom := errors.New("boom")
		f.fail = func(_ string, n int) error {
			if n == 2 {
				return boom
			}
			return nil
		}
		p := New(f.fetch, nil, nil, []string{"a"}, 10*time.Second)
		stop := run(p)
		defer stop()

		synctest.Wait()
		snap := p.Snapshot()
		mrs, st := snap.MRs, snap.Statuses
		firstUpdate := st[0].LastUpdated
		if len(mrs) != 1 || mrs[0].IID != 1 || st[0].Err != nil || firstUpdate.IsZero() {
			t.Fatalf("after success: %v %+v", mrs, st)
		}

		time.Sleep(10 * time.Second)
		synctest.Wait()
		snap = p.Snapshot()
		mrs, st = snap.MRs, snap.Statuses
		if len(mrs) != 1 || mrs[0].IID != 1 || st[0].Err != boom || !st[0].LastUpdated.Equal(firstUpdate) {
			t.Fatalf("after failure: %v %+v", mrs, st)
		}

		time.Sleep(10 * time.Second)
		synctest.Wait()
		snap = p.Snapshot()
		mrs, st = snap.MRs, snap.Statuses
		if len(mrs) != 1 || mrs[0].IID != 3 || st[0].Err != nil {
			t.Fatalf("after recovery: %v %+v", mrs, st)
		}
	})
}

func TestCFG4_MR7_ReconfigurePollsNewReposFirst(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newFake()
		p := New(f.fetch, nil, nil, []string{"a", "b"}, 20*time.Second)
		stop := run(p)

		time.Sleep(5 * time.Second)
		p.Reconfigure([]string{"b", "c"}, 40*time.Second)
		synctest.Wait()

		snap := p.Snapshot()
		mrs, st := snap.MRs, snap.Statuses
		if len(st) != 2 || st[0].Name != "b" || st[1].Name != "c" || !st[1].Polled() {
			t.Errorf("statuses = %+v", st)
		}
		for _, mr := range mrs {
			if mr.Repo == "a" {
				t.Errorf("removed repo a still in snapshot")
			}
		}

		time.Sleep(45 * time.Second)
		stop()
		// c right away; then the new 20 s slot from c's start.
		assertCalls(t, f, "a@0", "b@0", "c@5", "b@25", "c@45")
	})
}

func TestCFG4_NoReposIdlesUntilReconfigured(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newFake()
		p := New(f.fetch, nil, nil, nil, 10*time.Second)
		stop := run(p)
		defer stop()

		time.Sleep(time.Minute)
		p.Reconfigure([]string{"a"}, 10*time.Second)
		synctest.Wait()
		assertCalls(t, f, "a@60")
	})
}

func TestDISC1_DISC2_DISC3_DiscoveredReposPolledAndDropped(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newFake()
		found := [][]string{{"d1", "m"}, {"d2"}}
		n := 0
		discover := func(context.Context) ([]string, error) { n++; return found[n-1], nil }
		p := New(f.fetch, discover, nil, []string{"m"}, time.Hour)
		stop := run(p)
		defer stop()

		synctest.Wait()
		st := p.Snapshot().Statuses
		if len(st) != 2 || st[0].Source != Manual || st[1].Name != "d1" || st[1].Source != Discovered {
			t.Fatalf("statuses = %+v", st) // manual wins for m
		}
		assertCalls(t, f, "m@0", "d1@0") // discovery ran before the first polls

		time.Sleep(discoveryInterval)
		synctest.Wait()
		snap := p.Snapshot()
		mrs, st := snap.MRs, snap.Statuses
		if len(st) != 2 || st[1].Name != "d2" {
			t.Errorf("statuses = %+v", st)
		}
		for _, mr := range mrs {
			if mr.Repo == "d1" {
				t.Error("dropped repo d1 still in snapshot")
			}
		}
	})
}

func TestDISC4_FailureKeepsLastDiscoveredAndReportsError_MR8(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newFake()
		boom := errors.New("boom")
		n := 0
		discover := func(context.Context) ([]string, error) {
			if n++; n == 2 {
				return nil, boom
			}
			return []string{"d"}, nil
		}
		p := New(f.fetch, discover, nil, nil, time.Hour)
		stop := run(p)
		defer stop()

		synctest.Wait()
		if snap := p.Snapshot(); snap.DiscoveryErr != nil || snap.Event.Kind != Polled || snap.Event.Repo != "d" {
			t.Errorf("status = %+v, %v", snap.Event, snap.DiscoveryErr)
		}
		time.Sleep(discoveryInterval)
		synctest.Wait()
		snap := p.Snapshot()
		if st := snap.Statuses; snap.DiscoveryErr != boom || len(st) != 1 || st[0].Name != "d" {
			t.Errorf("err = %v, statuses = %+v", snap.DiscoveryErr, snap.Statuses)
		}
	})
}

func TestMR8_FinishedDiscoveryRestoresPreviousEvent(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := New(newFake().fetch, func(context.Context) ([]string, error) { return nil, nil }, nil, nil, time.Hour)
		stop := run(p)
		defer stop()
		synctest.Wait()
		if ev := p.Snapshot().Event; ev != nil {
			t.Errorf("event = %+v, want none", ev)
		}
	})
}

func TestDISC2_RediscoverRunsDiscoveryNow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := 0
		p := New(newFake().fetch, func(context.Context) ([]string, error) { n++; return nil, nil }, nil, nil, time.Hour)
		stop := run(p)
		defer stop()
		synctest.Wait()
		p.Rediscover()
		synctest.Wait()
		if n != 2 {
			t.Errorf("discoveries = %d, want 2", n)
		}
	})
}

func TestREF2_REF3_ChangesAreReportedAndRevisionFollowsTheMRs(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var title atomic.Value
		title.Store("one")
		fetch := func(_ context.Context, repo string) ([]gitlab.MergeRequest, error) {
			return []gitlab.MergeRequest{{Repo: repo, Title: title.Load().(string)}}, nil
		}
		var changes atomic.Int32
		p := New(fetch, nil, func() { changes.Add(1) }, []string{"a"}, 10*time.Second)
		if changes.Load() != 0 {
			t.Fatal("New reported a change; its listener may not exist yet")
		}
		stop := run(p)
		defer stop()

		synctest.Wait()
		rev, seen := p.Snapshot().Revision, changes.Load()
		if seen == 0 {
			t.Fatal("first poll was not reported")
		}

		time.Sleep(10 * time.Second) // same MRs again: only the status line changes
		synctest.Wait()
		if got := p.Snapshot().Revision; got != rev {
			t.Errorf("revision %d -> %d without a change of the MRs", rev, got)
		}
		if changes.Load() == seen {
			t.Error("second poll was not reported")
		}

		title.Store("two")
		time.Sleep(10 * time.Second)
		synctest.Wait()
		changed := p.Snapshot().Revision
		if changed <= rev {
			t.Errorf("revision stayed %d although an MR changed", rev)
		}

		p.Reconfigure([]string{"a"}, 10*time.Second) // same repos: the lists cannot have changed
		if got := p.Snapshot().Revision; got != changed {
			t.Errorf("revision %d -> %d although the repos stayed the same", changed, got)
		}

		seen = changes.Load()
		p.Reconfigure(nil, 10*time.Second) // the repo and its MRs leave the snapshot (DISC-3)
		if got := p.Snapshot().Revision; got <= changed || changes.Load() == seen {
			t.Errorf("removing a repo: revision %d -> %d, reported %v", changed, got, changes.Load() != seen)
		}
	})
}
