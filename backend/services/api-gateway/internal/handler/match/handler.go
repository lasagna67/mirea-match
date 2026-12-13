package match

import (
	"context"
	"net/http"
	"slices"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
)

type Backend interface {
	ListConfirmedMatches(ctx context.Context, userID string, pagination Pagination) (Page, error)
	GetMatch(ctx context.Context, userID, matchID string) (Match, error)
	DiscoveryBackend
	SwipeBackend
}

type SwipeBackend interface {
	ApplySwipe(ctx context.Context, userID, targetUserID, decision string) (*Match, error)
	ListIncomingLikes(ctx context.Context, userID string, pagination Pagination) (IncomingLikePage, error)
}

type DiscoveryBackend interface {
	ListDiscovery(ctx context.Context, userID string, query DiscoveryQuery) (DiscoveryPage, error)
}

type DismissalBackend interface {
	// DismissIncomingLike hides the incoming like without changing the swipe.
	DismissIncomingLike(ctx context.Context, userID, fromUserID string) error
}

type CancellationBackend interface {
	CancelMatch(ctx context.Context, userID, matchID string) (Match, error)
}

type Handler struct {
	Backend       Backend
	Discovery     DiscoveryBackend
	Swipes        SwipeBackend
	Dismissals    DismissalBackend
	Cancellations CancellationBackend
}

func (h Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/matches", h.listConfirmed)
	mux.HandleFunc("GET /api/v1/matches/{matchId}", h.get)
	mux.HandleFunc("GET /api/v1/discovery", requireStudent(h.listDiscovery))
	mux.HandleFunc("PUT /api/v1/me/swipes/{targetUserId}", middleware.RequireCSRF(requireStudent(h.applySwipe)))
	mux.HandleFunc("GET /api/v1/me/incoming-likes", requireStudent(h.listIncomingLikes))
	if h.Dismissals != nil {
		mux.HandleFunc("PUT /api/v1/me/incoming-likes/{fromUserId}/dismissal", middleware.RequireCSRF(h.dismissIncomingLike))
	}
	if h.Cancellations != nil {
		mux.HandleFunc("PATCH /api/v1/matches/{matchId}", middleware.RequireCSRF(h.cancelMatch))
	}
}

func (h Handler) swipeBackend() SwipeBackend {
	if h.Swipes != nil {
		return h.Swipes
	}
	return h.Backend
}

func requireStudent(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !slices.Contains(middleware.Roles(r.Context()), "STUDENT") {
			httpresponse.Forbidden(w, r)
			return
		}
		next(w, r)
	}
}
