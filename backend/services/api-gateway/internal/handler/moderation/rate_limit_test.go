package moderation

import (
	"testing"
	"time"
)

func TestReportLimiterSlidingWindow(t *testing.T) {
	start := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	now := start
	limiter := newReportLimiter(func() time.Time { return now })
	for i := range reportLimit {
		now = start.Add(time.Duration(i) * 10 * time.Minute)
		if retry := limiter.reserve("reporter"); retry != 0 {
			t.Fatalf("attempt %d has to wait %s", i+1, retry)
		}
	}

	now = start.Add(time.Hour - 500*time.Millisecond)
	if retry := limiter.reserve("reporter"); retry != 500*time.Millisecond {
		t.Fatalf("wait before expiry = %s, want 500ms", retry)
	}
	now = start.Add(time.Hour)
	if retry := limiter.reserve("reporter"); retry != 0 {
		t.Fatalf("first attempt should expire exactly at one hour, wait = %s", retry)
	}
	if retry := limiter.reserve("reporter"); retry != 10*time.Minute {
		t.Fatalf("remaining attempts should still count, wait = %s", retry)
	}

	now = start.Add(3 * time.Hour)
	limiter.reserve("another-reporter")
	if _, exists := limiter.attempts["reporter"]; exists {
		t.Fatal("expected expired reporter to be removed")
	}
}

func TestReportLimiterConcurrentAttempts(t *testing.T) {
	now := time.Now()
	limiter := newReportLimiter(func() time.Time { return now })
	const total = 32
	start := make(chan struct{})
	results := make(chan time.Duration, total)
	for range total {
		go func() {
			<-start
			results <- limiter.reserve("reporter")
		}()
	}
	close(start)

	allowed := 0
	for range total {
		switch retry := <-results; retry {
		case 0:
			allowed++
		case reportWindow:
		default:
			t.Fatalf("unexpected wait %s", retry)
		}
	}
	if allowed != reportLimit {
		t.Fatalf("allowed %d simultaneous attempts, want %d", allowed, reportLimit)
	}
}
