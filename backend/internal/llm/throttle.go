package llm

import (
	"context"
	"sync"
	"time"
)

// Throttle is a simple token-bucket-ish rate limiter.
// Allows up to `n` calls per `window`. Wait blocks until a slot opens.
type Throttle struct {
	n      int
	window time.Duration

	mu    sync.Mutex
	slots []time.Time // timestamps of recent calls
}

// NewThrottle creates a rate limiter for n calls per window.
// Example: NewThrottle(10, time.Minute) → max 10 calls/minute.
func NewThrottle(n int, window time.Duration) *Throttle {
	return &Throttle{
		n:      n,
		window: window,
		slots:  make([]time.Time, 0, n),
	}
}

// Wait blocks until a slot is available or ctx is cancelled.
// Records the call timestamp on success.
func (t *Throttle) Wait(ctx context.Context) error {
	for {
		t.mu.Lock()
		now := time.Now()
		cutoff := now.Add(-t.window)

		// prune expired
		fresh := t.slots[:0]
		for _, ts := range t.slots {
			if ts.After(cutoff) {
				fresh = append(fresh, ts)
			}
		}
		t.slots = fresh

		if len(t.slots) < t.n {
			t.slots = append(t.slots, now)
			t.mu.Unlock()
			return nil
		}

		// slot dolu — en eskinin expire olmasını bekle
		oldest := t.slots[0]
		t.mu.Unlock()

		waitFor := time.Until(oldest.Add(t.window)) + 50*time.Millisecond

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(waitFor):
			// loop and retry
		}
	}
}

// Reset clears all recorded slots.
func (t *Throttle) Reset() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.slots = t.slots[:0]
}
