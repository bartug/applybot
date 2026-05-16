package llm

import (
	"context"
	"testing"
	"time"
)

func TestThrottle_AllowsUpToN(t *testing.T) {
	th := NewThrottle(3, time.Second)
	ctx := context.Background()
	start := time.Now()
	for i := 0; i < 3; i++ {
		if err := th.Wait(ctx); err != nil {
			t.Fatalf("call %d: %v", i, err)
		}
	}
	if elapsed := time.Since(start); elapsed > 50*time.Millisecond {
		t.Errorf("3 calls should be instant, took %v", elapsed)
	}
}

func TestThrottle_BlocksAfterN(t *testing.T) {
	th := NewThrottle(2, 200*time.Millisecond)
	ctx := context.Background()

	// İlk iki call hızlı geçer
	_ = th.Wait(ctx)
	_ = th.Wait(ctx)

	// Üçüncü call ~200ms bekleyecek
	start := time.Now()
	if err := th.Wait(ctx); err != nil {
		t.Fatalf("third wait: %v", err)
	}
	elapsed := time.Since(start)
	if elapsed < 150*time.Millisecond {
		t.Errorf("third call should have waited ~200ms, got %v", elapsed)
	}
	if elapsed > 300*time.Millisecond {
		t.Errorf("third call waited too long: %v", elapsed)
	}
}

func TestThrottle_RespectsContext(t *testing.T) {
	th := NewThrottle(1, time.Hour)
	ctx := context.Background()
	_ = th.Wait(ctx) // ilk slot dolu

	cctx, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
	defer cancel()

	start := time.Now()
	err := th.Wait(cctx)
	if err == nil {
		t.Fatal("expected ctx deadline error")
	}
	if elapsed := time.Since(start); elapsed > 200*time.Millisecond {
		t.Errorf("ctx cancel honored too late: %v", elapsed)
	}
}
