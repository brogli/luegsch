package gitlab

import (
	"context"
	"sync"
	"time"
)

// Gate lets one GitLab call start per Gap (POLL-7).
type Gate struct {
	Gap time.Duration

	mu   sync.Mutex
	next time.Time // earliest start of the next call
}

// wait blocks until the caller's turn. A nil Gate never blocks.
func (g *Gate) wait(ctx context.Context) error {
	if g == nil {
		return nil
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(time.Until(g.reserve())):
		return nil
	}
}

func (g *Gate) reserve() time.Time {
	g.mu.Lock()
	defer g.mu.Unlock()
	start := g.next
	if now := time.Now(); now.After(start) {
		start = now
	}
	g.next = start.Add(g.Gap)
	return start
}
