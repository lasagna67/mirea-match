package profile

import (
	"sync"
	"testing"
	"time"
)

func TestCatalogWriteLimiterSlidingWindow(t *testing.T) {
	l := catalogWriteLimiter{requests: make(map[string][]time.Time)}
	now := time.Unix(1000, 0)
	clock := func() time.Time { return now }

	var inFlight sync.WaitGroup
	results := make(chan time.Duration, catalogWriteLimit+2)
	for range cap(results) {
		inFlight.Go(func() { results <- l.take("admin", clock) })
	}
	inFlight.Wait()
	close(results)

	var allowed int
	for wait := range results {
		if wait == 0 {
			allowed++
		} else if wait != time.Minute {
			t.Errorf("wait = %v, want 1m", wait)
		}
	}
	if allowed != catalogWriteLimit {
		t.Fatalf("allowed %d writes, want %d", allowed, catalogWriteLimit)
	}
	if wait := l.take("other-admin", clock); wait != 0 {
		t.Fatalf("other admin must have own quota, wait = %v", wait)
	}
	now = now.Add(59 * time.Second)
	if wait := l.take("admin", clock); wait != time.Second {
		t.Fatalf("unexpected wait near expiry: %v", wait)
	}
	now = now.Add(time.Second)
	if wait := l.take("admin", clock); wait != 0 {
		t.Fatalf("quota should be available again, wait = %v", wait)
	}
	if _, exists := l.requests["other-admin"]; exists {
		t.Fatal("expired quota was not removed")
	}
}
