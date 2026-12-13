package app

import (
	"context"
	"net/http"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/auth"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/chat"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/event"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/match"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/moderation"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/notification"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/profile"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/requestid"
)

type routeDependencies struct {
	verifySession middleware.VerifySession
	auth          auth.Handler
	chats         chat.Handler
	profiles      profile.Handler
	matches       match.Handler
	moderation    moderation.Handler
	events        event.Handler
	notifications notification.Handler
	checkReady    func(context.Context) error
}

func registerRoutes(mux *http.ServeMux, deps routeDependencies) {
	if deps.verifySession == nil && deps.auth.Backend != nil {
		deps.verifySession = deps.auth.VerifySession
	}
	mux.HandleFunc("GET /health", handler.Health)
	mux.Handle("GET /ready", requestid.Assign(http.HandlerFunc(deps.ready)))

	api := http.NewServeMux()
	deps.auth.RegisterRoutes(api)
	deps.chats.RegisterRoutes(api)
	deps.profiles.RegisterRoutes(api)
	deps.matches.RegisterRoutes(api)
	deps.moderation.RegisterRoutes(api)
	deps.events.RegisterRoutes(api)
	deps.notifications.RegisterRoutes(api)
	mux.Handle("/api/v1/", requestid.Assign(apiGroup(api, deps.verifySession)))
}

func (deps routeDependencies) ready(w http.ResponseWriter, r *http.Request) {
	if deps.verifySession == nil || deps.events.ListEvents == nil || deps.events.Backend == nil ||
		deps.profiles.Profile == nil || deps.profiles.Catalog == nil || deps.profiles.Avatar == nil ||
		(deps.matches.Discovery == nil && deps.matches.Backend == nil) || deps.chats.Backend == nil ||
		deps.moderation.Backend == nil || deps.checkReady == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), time.Second)
	defer cancel()
	if err := deps.checkReady(ctx); err != nil {
		httpresponse.Unavailable(w, r)
		return
	}
	httpresponse.JSON(w, http.StatusOK, struct {
		Status string `json:"status"`
	}{Status: "ok"})
}

func apiGroup(mux *http.ServeMux, verify middleware.VerifySession) http.Handler {
	protected := middleware.RequireSession(verify, mux)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		matched, pattern := mux.Handler(r)
		switch pattern {
		case "":
			// ServeMux calculates Allow. Replace only its error body.
			matched.ServeHTTP(muxErrorWriter{w, r}, r)
		case "POST /api/v1/auth/login", "POST /api/v1/auth/refresh", "POST /api/v1/auth/logout", "GET /api/v1/me":
			// Auth handlers validate their own credentials. /me returns the session from the same check.
			mux.ServeHTTP(w, r)
		default:
			protected.ServeHTTP(w, r)
		}
	})
}

type muxErrorWriter struct {
	http.ResponseWriter
	request *http.Request
}

func (w muxErrorWriter) WriteHeader(status int) {
	switch status {
	case http.StatusMethodNotAllowed:
		httpresponse.MethodNotAllowed(w.ResponseWriter, w.request)
	default:
		httpresponse.NotFound(w.ResponseWriter, w.request)
	}
}

func (w muxErrorWriter) Write(body []byte) (int, error) {
	return len(body), nil
}
