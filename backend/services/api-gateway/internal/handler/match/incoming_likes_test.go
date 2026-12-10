package match_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/match"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestIncomingLikes(t *testing.T) {
	cursor := "next-page"
	like := match.IncomingLike{
		Sender:    match.UserPreview{UserID: targetUserID, DisplayName: "Анна"},
		CreatedAt: time.Date(2026, 12, 9, 13, 30, 0, 0, time.FixedZone("MSK", 3*60*60)),
	}
	tests := []struct {
		name       string
		query      string
		pagination match.Pagination
		page       match.IncomingLikePage
		err        error
		wantStatus int
	}{
		{"empty list", "", match.Pagination{Limit: 20}, match.IncomingLikePage{}, nil, http.StatusOK},
		{"next page", "?cursor=previous&limit=5&userId=untrusted", match.Pagination{Cursor: "previous", Limit: 5},
			match.IncomingLikePage{Items: []match.IncomingLike{like}, NextCursor: &cursor}, nil, http.StatusOK},
		{"bad limit", "?limit=0", match.Pagination{}, match.IncomingLikePage{}, nil, http.StatusBadRequest},
		{"unavailable scenario", "", match.Pagination{Limit: 20}, match.IncomingLikePage{},
			status.Error(codes.NotFound, "incoming likes are disabled"), http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			backend := &fakeIncomingLikesBackend{page: tt.page, err: tt.err}
			resp := callMatch(backend, "/api/v1/me/incoming-likes"+tt.query)
			if resp.Code != tt.wantStatus || backend.pagination != tt.pagination {
				t.Fatalf("status = %d, pagination = %+v, response = %s", resp.Code, backend.pagination, resp.Body)
			}
			if tt.wantStatus == http.StatusBadRequest {
				if backend.viewer != "" {
					t.Fatal("invalid request reached the backend")
				}
				return
			}
			if backend.viewer != viewerID {
				t.Fatalf("unexpected viewer ID: %q", backend.viewer)
			}
			if tt.wantStatus != http.StatusOK {
				return
			}
			var page struct {
				Items []struct {
					Sender    match.UserPreview `json:"sender"`
					CreatedAt string            `json:"createdAt"`
				} `json:"items"`
				NextCursor json.RawMessage `json:"nextCursor"`
			}
			if err := json.Unmarshal(resp.Body.Bytes(), &page); err != nil {
				t.Fatal(err)
			}
			if page.Items == nil || len(page.Items) != len(tt.page.Items) {
				t.Fatalf("unexpected items: %s", resp.Body)
			}
			if len(page.Items) == 0 && string(page.NextCursor) != "null" {
				t.Fatalf("unexpected empty page: %s", resp.Body)
			}
			if len(page.Items) == 1 && (page.Items[0].Sender.UserID != targetUserID ||
				page.Items[0].CreatedAt != "2026-12-09T10:30:00Z" || string(page.NextCursor) != `"next-page"`) {
				t.Fatalf("unexpected incoming like: %s", resp.Body)
			}
		})
	}
}

type fakeIncomingLikesBackend struct {
	match.Backend
	viewer     string
	pagination match.Pagination
	page       match.IncomingLikePage
	err        error
}

func (b *fakeIncomingLikesBackend) ListIncomingLikes(_ context.Context, userID string, pagination match.Pagination) (match.IncomingLikePage, error) {
	b.viewer, b.pagination = userID, pagination
	return b.page, b.err
}
