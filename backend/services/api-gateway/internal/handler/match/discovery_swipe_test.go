package match_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/match"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	targetUserID = "692eb923-518b-4b6a-9c44-71ac6727497e"
	filterTagID  = "cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc92"
	filterGoalID = "cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc93"
)

func TestDiscoveryFilters(t *testing.T) {
	backend := &fakeDiscoverySwipeBackend{}
	path := "/api/v1/discovery?mode=TEAM&institute=ICT&institute=IT&course=2&course=3" +
		"&tagId=" + filterTagID + "&goalId=" + filterGoalID + "&eventId=" + matchID + "&cursor=a%2Bb&limit=5"
	resp := callMatch(backend, path)
	want := match.DiscoveryQuery{
		Mode: "TEAM", Institutes: []string{"ICT", "IT"}, Courses: []int{2, 3}, TagIDs: []string{filterTagID},
		GoalIDs: []string{filterGoalID}, EventID: matchID, Pagination: match.Pagination{Cursor: "a+b", Limit: 5},
	}
	if resp.Code != 200 || backend.viewer != viewerID || !reflect.DeepEqual(backend.query, want) {
		t.Fatalf("status = %d, viewer = %q, query = %+v, body = %s", resp.Code, backend.viewer, backend.query, resp.Body)
	}
	var response struct {
		Items []struct {
			Tags  json.RawMessage `json:"tags"`
			Goals json.RawMessage `json:"goals"`
		} `json:"items"`
		NextCursor json.RawMessage `json:"nextCursor"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if len(response.Items) != 1 || string(response.Items[0].Tags) != "[]" ||
		string(response.Items[0].Goals) != "[]" || string(response.NextCursor) != "null" {
		t.Fatalf("unexpected discovery response: %s", resp.Body)
	}
}

func TestDiscoveryRejectsInvalidFilters(t *testing.T) {
	for _, query := range []string{
		"mode=OTHER", "mode=TEAM&mode=FRIENDS", "institute=", "course=2&course=02", "course=7",
		"eventId=wrong", "tagId=" + filterTagID + "&tagId=" + strings.ToUpper(filterTagID),
	} {
		t.Run(query, func(t *testing.T) {
			backend := &fakeDiscoverySwipeBackend{}
			resp := callMatch(backend, "/api/v1/discovery?"+query)
			if resp.Code != 400 || backend.viewer != "" {
				t.Fatalf("invalid filter reached backend or had wrong response: %d %s", resp.Code, resp.Body)
			}
		})
	}
}

func TestApplySwipe(t *testing.T) {
	confirmed := pendingMatch()
	tests := []struct {
		name, target, body, csrf string
		match                    *match.Match
		err                      error
		status                   int
		wantDecision             string
	}{
		{"one-way like", targetUserID, `{"decision":"LIKE"}`, "test-csrf-token", nil, nil, 200, "LIKE"},
		{"matched", targetUserID, `{"decision":"LIKE"}`, "test-csrf-token", &confirmed, nil, 200, "LIKE"},
		{"dislike", targetUserID, `{"decision":"DISLIKE"}`, "test-csrf-token", nil, nil, 200, "DISLIKE"},
		{"missing CSRF", targetUserID, `{"decision":"LIKE"}`, "", nil, nil, 403, ""},
		{"invalid ID", "no-id", `{"decision":"LIKE"}`, "test-csrf-token", nil, nil, 400, ""},
		{"invalid decision", targetUserID, `{"decision":"SKIP"}`, "test-csrf-token", nil, nil, 422, ""},
		{"client cannot impersonate", targetUserID, `{"decision":"LIKE","userId":"someone else"}`, "test-csrf-token", nil, nil, 400, ""},
		{"conflict", targetUserID, `{"decision":"LIKE"}`, "test-csrf-token", nil, status.Error(codes.AlreadyExists, "swipe exists"), 409, "LIKE"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			backend := &fakeDiscoverySwipeBackend{item: tt.match, err: tt.err}
			req := httptest.NewRequest(http.MethodPut, "/api/v1/me/swipes/"+tt.target, strings.NewReader(tt.body))
			req.AddCookie(&http.Cookie{Name: middleware.AccessCookieName, Value: "access"})
			req.Header.Set("Content-Type", "application/json")
			if tt.csrf != "" {
				req.Header.Set("X-CSRF-Token", tt.csrf)
			}
			resp := httptest.NewRecorder()
			matchRoutes(backend).ServeHTTP(resp, req)
			if resp.Code != tt.status || backend.decision != tt.wantDecision {
				t.Fatalf("status = %d, decision = %q, body = %s", resp.Code, backend.decision, resp.Body)
			}
			if tt.wantDecision != "" && (backend.viewer != viewerID || backend.target != targetUserID) {
				t.Fatalf("viewer = %q, target = %q", backend.viewer, backend.target)
			}
			if tt.status != 200 {
				return
			}
			var body struct {
				Match json.RawMessage `json:"match"`
			}
			if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if tt.match == nil && string(body.Match) != "null" || tt.match != nil && !strings.Contains(string(body.Match), matchID) {
				t.Fatalf("unexpected swipe response: %s", resp.Body)
			}
		})
	}
}

type fakeDiscoverySwipeBackend struct {
	match.Backend
	viewer   string
	query    match.DiscoveryQuery
	target   string
	decision string
	item     *match.Match
	err      error
}

func (b *fakeDiscoverySwipeBackend) ListDiscovery(_ context.Context, userID string, query match.DiscoveryQuery) (match.DiscoveryPage, error) {
	b.viewer, b.query = userID, query
	return match.DiscoveryPage{Items: []match.ProfileCard{{UserPreview: match.UserPreview{
		UserID: targetUserID, DisplayName: "Анна",
	}}}}, nil
}

func (b *fakeDiscoverySwipeBackend) ApplySwipe(_ context.Context, userID, target, decision string) (*match.Match, error) {
	b.viewer, b.target, b.decision = userID, target, decision
	return b.item, b.err
}
