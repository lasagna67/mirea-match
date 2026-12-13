package match_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/match"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	viewerID = "d48b72dd-f191-4d2a-abb8-13213955e996"
	matchID  = "78823658-a9dd-4f75-b38a-a4309ec0116a"
	chatID   = "16d9d59d-b262-4aaa-8256-012f477cf109"
)

func TestListConfirmedMatches(t *testing.T) {
	tests := []struct {
		name, query string
		pagination  match.Pagination
		items       []match.Match
		status      int
	}{
		{"empty page", "", match.Pagination{Limit: 20}, nil, 200},
		{"cursor and limit", "?cursor=next%2Bpage&limit=5", match.Pagination{Cursor: "next+page", Limit: 5}, []match.Match{pendingMatch()}, 200},
		{"invalid limit", "?limit=0", match.Pagination{}, nil, 400},
		{"duplicate cursor", "?cursor=first&cursor=second", match.Pagination{}, nil, 400},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			backend := &fakeMatchBackend{page: match.Page{Items: tt.items}}
			resp := callMatch(backend, "/api/v1/matches"+tt.query)
			if resp.Code != tt.status || backend.pagination != tt.pagination {
				t.Fatalf("status = %d, pagination = %+v, body = %s", resp.Code, backend.pagination, resp.Body)
			}
			if tt.status != 200 {
				return
			}
			if backend.viewer != viewerID {
				t.Fatalf("unexpected viewer ID: %q", backend.viewer)
			}
			var page struct {
				Items      []json.RawMessage `json:"items"`
				NextCursor json.RawMessage   `json:"nextCursor"`
			}
			if err := json.Unmarshal(resp.Body.Bytes(), &page); err != nil {
				t.Fatal(err)
			}
			if page.Items == nil || len(page.Items) != len(tt.items) || string(page.NextCursor) != "null" {
				t.Fatalf("unexpected page: %s", resp.Body)
			}
		})
	}
}

func TestGetMatch(t *testing.T) {
	pending := pendingMatch()
	ready := pending
	ready.ChatStatus = "READY"
	id := chatID
	ready.ChatID = &id
	invalid := ready
	invalid.ChatID = nil
	tests := []struct {
		name, pathID string
		item         match.Match
		err          error
		status       int
	}{
		{"pending chat", matchID, pending, nil, 200},
		{"ready chat", matchID, ready, nil, 200},
		{"missing match", matchID, match.Match{}, status.Error(codes.NotFound, "missing"), 404},
		{"someone else's match", matchID, match.Match{}, status.Error(codes.PermissionDenied, "not a member"), 404},
		{"malformed ID", "not-a-uuid", match.Match{}, nil, 404},
		{"chat backend failure", matchID, match.Match{}, status.Error(codes.Unavailable, "chat down"), 503},
		{"invalid ready response", matchID, invalid, nil, 503},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			backend := &fakeMatchBackend{item: tt.item, err: tt.err}
			resp := callMatch(backend, "/api/v1/matches/"+tt.pathID+"?userId=untrusted")
			if resp.Code != tt.status {
				t.Fatalf("status = %d, want %d, body = %s", resp.Code, tt.status, resp.Body)
			}
			if tt.pathID == matchID && (backend.viewer != viewerID || backend.target != matchID) {
				t.Fatalf("unexpected viewer %q or match %q", backend.viewer, backend.target)
			}
			if tt.pathID != matchID && backend.target != "" {
				t.Fatal("invalid ID should not reach Match")
			}
			if tt.status != 200 {
				return
			}
			var body struct {
				ChatStatus string          `json:"chatStatus"`
				ChatID     json.RawMessage `json:"chatId"`
				MatchedAt  string          `json:"matchedAt"`
			}
			if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			wantChatID := "null"
			if tt.item.ChatID != nil {
				wantChatID = `"` + *tt.item.ChatID + `"`
			}
			if body.ChatStatus != tt.item.ChatStatus || string(body.ChatID) != wantChatID || body.MatchedAt != "2026-12-09T10:00:00Z" {
				t.Fatalf("unexpected match details: %s", resp.Body)
			}
		})
	}
}

func pendingMatch() match.Match {
	return match.Match{
		MatchID: matchID,
		Participant: match.UserPreview{
			UserID:      "692eb923-518b-4b6a-9c44-71ac6727497e",
			DisplayName: "Анна",
		},
		Status:     "CONFIRMED",
		ChatStatus: "PENDING",
		MatchedAt:  time.Date(2026, 12, 9, 13, 0, 0, 0, time.FixedZone("MSK", 3*60*60)),
	}
}

func callMatch(backend match.Backend, path string) *httptest.ResponseRecorder {
	handler := matchRoutes(backend)
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.AddCookie(&http.Cookie{Name: middleware.AccessCookieName, Value: "access"})
	resp := httptest.NewRecorder()
	handler.ServeHTTP(resp, req)
	return resp
}

func matchRoutes(backend match.Backend) http.Handler {
	mux := http.NewServeMux()
	match.Handler{Backend: backend}.RegisterRoutes(mux)
	return middleware.RequireSession(func(context.Context, string) (middleware.Session, error) {
		return middleware.Session{UserID: viewerID, CSRFToken: "test-csrf-token", Roles: []string{"STUDENT"}}, nil
	}, mux)
}

type fakeMatchBackend struct {
	match.Backend
	viewer     string
	target     string
	pagination match.Pagination
	page       match.Page
	item       match.Match
	err        error
}

func (b *fakeMatchBackend) ListConfirmedMatches(_ context.Context, userID string, pagination match.Pagination) (match.Page, error) {
	b.viewer, b.pagination = userID, pagination
	return b.page, b.err
}

func (b *fakeMatchBackend) GetMatch(_ context.Context, userID, matchID string) (match.Match, error) {
	b.viewer, b.target = userID, matchID
	return b.item, b.err
}
