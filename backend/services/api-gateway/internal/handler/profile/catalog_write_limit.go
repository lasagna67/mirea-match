package profile

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
)

const (
	catalogWriteLimit  = 50
	catalogWriteWindow = time.Minute
)

type catalogWriteLimiter struct {
	mu       sync.Mutex
	requests map[string][]time.Time
	sweepAt  time.Time
}

func (l *catalogWriteLimiter) wrap(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := strings.ToLower(middleware.UserID(r.Context()))
		if wait := l.take(userID, time.Now); wait > 0 {
			seconds := int64((wait + time.Second - 1) / time.Second)
			httpresponse.TooManyRequests(w, r, seconds)
			return
		}
		next(w, r)
	}
}

// take reserves one slot in the admin's sliding window or returns the remaining wait.
func (l *catalogWriteLimiter) take(userID string, clock func() time.Time) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := clock()
	cutoff := now.Add(-catalogWriteWindow)
	if !now.Before(l.sweepAt) {
		for id, requests := range l.requests {
			if !requests[len(requests)-1].After(cutoff) {
				delete(l.requests, id)
			}
		}
		l.sweepAt = now.Add(catalogWriteWindow)
	}

	requests := l.requests[userID]
	expired := 0
	for expired < len(requests) && !requests[expired].After(cutoff) {
		expired++
	}
	if len(requests)-expired == catalogWriteLimit {
		return requests[expired].Add(catalogWriteWindow).Sub(now)
	}
	if expired > 0 {
		requests = requests[:copy(requests, requests[expired:])]
	}
	l.requests[userID] = append(requests, now)
	return 0
}
