package gitlab

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

// POLL-7: concurrent callers start one gap apart.
func TestGateSpacesCalls(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := &Gate{Gap: 2 * time.Second}
		begin := time.Now()
		starts := make(chan time.Duration, 3)
		for range 3 {
			go func() {
				if err := g.wait(t.Context()); err != nil {
					t.Error(err)
				}
				starts <- time.Since(begin)
			}()
		}
		for _, want := range []time.Duration{0, 2 * time.Second, 4 * time.Second} {
			if got := <-starts; got != want {
				t.Errorf("call started after %v, want %v", got, want)
			}
		}
	})
}

// POLL-7: an idle gate lets the next call start at once.
func TestGateIdle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := &Gate{Gap: 2 * time.Second}
		_ = g.wait(t.Context())
		time.Sleep(time.Minute)
		begin := time.Now()
		_ = g.wait(t.Context())
		if got := time.Since(begin); got != 0 {
			t.Errorf("call waited %v, want 0", got)
		}
	})
}

func TestGateCanceled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := &Gate{Gap: 2 * time.Second}
		_ = g.wait(t.Context())
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if err := g.wait(ctx); !errors.Is(err, context.Canceled) {
			t.Errorf("wait() err = %v, want context.Canceled", err)
		}
	})
}
