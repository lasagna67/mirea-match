package moderation

import (
	"sync"
	"time"
)

const (
	reportLimit  = 5
	reportWindow = time.Hour
)

type reportLimiter struct {
	mu        sync.Mutex
	attempts  map[string][]time.Time
	nextSweep time.Time
	now       func() time.Time
}

func newReportLimiter(now func() time.Time) *reportLimiter {
	return &reportLimiter{attempts: make(map[string][]time.Time), now: now}
}

// reserve records an allowed attempt, or returns the time until a slot opens.
func (l *reportLimiter) reserve(userID string) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	cutoff := now.Add(-reportWindow)
	if !now.Before(l.nextSweep) {
		for user, attempts := range l.attempts {
			if !attempts[len(attempts)-1].After(cutoff) {
				delete(l.attempts, user)
			}
		}
		l.nextSweep = now.Add(reportWindow)
	}

	attempts := l.attempts[userID]
	for len(attempts) > 0 && !attempts[0].After(cutoff) {
		attempts = attempts[1:]
	}
	if len(attempts) == reportLimit {
		return attempts[0].Add(reportWindow).Sub(now)
	}
	l.attempts[userID] = append(attempts, now)
	return 0
}
