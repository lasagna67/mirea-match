package profile_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/profile"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestProfileReadRoutes(t *testing.T) {
	const viewer = "d48b72dd-f191-4d2a-abb8-13213955e996"
	const owner = "692eb923-518b-4b6a-9c44-71ac6727497e"
	tests := []struct {
		name       string
		path       string
		token      string
		backendErr error
		wantStatus int
		wantTarget string
		wantCall   bool
	}{
		{"own incomplete", "/api/v1/me/profile?userId=" + owner, "access", nil, 200, viewer, true},
		{"public projection", "/api/v1/profiles/" + owner, "access", nil, 200, owner, true},
		{"public hidden", "/api/v1/profiles/" + owner, "access", status.Error(codes.NotFound, "hidden"), 404, owner, true},
		{"malformed ID", "/api/v1/profiles/unknown", "access", nil, 404, "", false},
		{"unauthenticated", "/api/v1/profiles/" + owner, "", nil, 401, "", false},
		{"unavailable", "/api/v1/me/profile", "access", status.Error(codes.Unavailable, "unavailable"), 503, viewer, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			backend := &testProfileBackend{err: tt.backendErr}
			routes := profileRoutes(profile.Handler{Profile: backend}, middleware.Session{UserID: viewer})
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			if tt.token != "" {
				req.AddCookie(&http.Cookie{Name: "matcher_session", Value: tt.token})
			}
			res := httptest.NewRecorder()
			routes.ServeHTTP(res, req)
			if res.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d, response = %s", res.Code, tt.wantStatus, res.Body)
			}
			if tt.wantCall && (backend.viewer != viewer || backend.target != tt.wantTarget) {
				t.Fatalf("backend received viewer %q and target %q", backend.viewer, backend.target)
			}
			if !tt.wantCall && backend.viewer != "" {
				t.Fatal("request should not reach Profile")
			}
			if res.Code != http.StatusOK {
				return
			}
			var body map[string]json.RawMessage
			if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if tt.wantTarget == viewer {
				if string(body["state"]) != `"INCOMPLETE"` || body["privacy"] == nil || body["firstName"] != nil {
					t.Fatalf("unexpected incomplete profile: %s", res.Body)
				}
				return
			}
			if string(body["interestedEventIds"]) != `["cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc92"]` ||
				string(body["tags"]) != "[]" || string(body["goals"]) != "[]" || body["email"] != nil || body["privacy"] != nil {
				t.Fatalf("unexpected public projection: %s", res.Body)
			}
		})
	}
}

func TestProfileWriteRoutes(t *testing.T) {
	const userID = "d48b72dd-f191-4d2a-abb8-13213955e996"
	const csrf = "valid-csrf-token"
	const full = `{"tagIds":[],"goalIds":[],"telegram":"@anna_dev"}`
	tests := []struct {
		name, method, body, token string
		status                    int
		created                   bool
		backendErr                error
		wantCall                  bool
	}{
		{"create", "PUT", full, csrf, 201, true, nil, true},
		{"replace", "PUT", full, csrf, 200, false, nil, true},
		{"clear tags", "PATCH", `{"tagIds":[]}`, csrf, 200, false, nil, true},
		{"missing CSRF", "PATCH", `{"tagIds":[]}`, "", 403, false, nil, false},
		{"invalid CSRF", "PUT", full, "wrong", 403, false, nil, false},
		{"required fields absent", "PUT", `{"telegram":"@anna_dev"}`, csrf, 422, false, nil, false},
		{"university fields in put", "PUT", `{"firstName":"Анна","tagIds":[],"goalIds":[]}`, csrf, 400, false, nil, false},
		{"empty patch", "PATCH", `{}`, csrf, 422, false, nil, false},
		{"null is not an empty list", "PATCH", `{"tagIds":null}`, csrf, 422, false, nil, false},
		{"duplicate tags", "PATCH", `{"tagIds":["cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc92","cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc92"]}`, csrf, 422, false, nil, false},
		{"university fields in patch", "PATCH", `{"course":2}`, csrf, 400, false, nil, false},
		{"client cannot overwrite user ID", "PATCH", `{"userId":"someone-else"}`, csrf, 400, false, nil, false},
		{"profile absent", "PATCH", `{"bio":""}`, csrf, 404, false, status.Error(codes.NotFound, "missing"), true},
		{"profile absent on put", "PUT", full, csrf, 404, false, status.Error(codes.NotFound, "missing"), true},
		{"conflict on university-controlled field", "PUT", full, csrf, 409, false, status.Error(codes.FailedPrecondition, "controlled"), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			backend := &testProfileBackend{created: tt.created, err: tt.backendErr}
			routes := profileRoutes(profile.Handler{Profile: backend}, middleware.Session{UserID: userID, CSRFToken: csrf})
			req := httptest.NewRequest(tt.method, "/api/v1/me/profile", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			if tt.token != "" {
				req.Header.Set("X-CSRF-Token", tt.token)
			}
			req.AddCookie(&http.Cookie{Name: "matcher_session", Value: "access"})
			res := httptest.NewRecorder()
			routes.ServeHTTP(res, req)
			if res.Code != tt.status || (backend.viewer != "") != tt.wantCall {
				t.Fatalf("status = %d, backend user = %q, response = %s", res.Code, backend.viewer, res.Body)
			}
			if tt.wantCall && backend.viewer != userID {
				t.Fatalf("unexpected user ID: %q", backend.viewer)
			}
			if tt.name == "clear tags" {
				changes := backend.changes
				if changes.TagIDs == nil || len(*changes.TagIDs) != 0 || changes.GoalIDs != nil || changes.Bio != nil {
					t.Fatalf("explicit empty tags or omitted fields were lost: %+v", changes)
				}
			}
		})
	}
}

func profileRoutes(handler profile.Handler, session middleware.Session) http.Handler {
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	return middleware.RequireSession(func(_ context.Context, token string) (middleware.Session, error) {
		if token != "access" {
			return middleware.Session{}, middleware.ErrInvalidSession
		}
		return session, nil
	}, mux)
}

type testProfileBackend struct {
	profile.AvatarBackend
	viewer         string
	target         string
	err            error
	changes        profile.Changes
	created        bool
	privacyChanges profile.PrivacyChanges
	removed        bool
}

func (b *testProfileBackend) GetOwnProfile(_ context.Context, userID string) (profile.OwnProfile, error) {
	b.viewer, b.target = userID, userID
	return profile.OwnProfile{UserID: userID, State: "INCOMPLETE"}, b.err
}

func (b *testProfileBackend) GetPublicProfile(_ context.Context, viewerID, profileUserID string) (profile.PublicProfile, error) {
	b.viewer, b.target = viewerID, profileUserID
	return profile.PublicProfile{
		UserID: profileUserID, DisplayName: "Анна",
		InterestedEventIDs: []string{"cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc92"},
	}, b.err
}

func (b *testProfileBackend) ReplaceOwnProfile(_ context.Context, userID string, changes profile.Changes) (profile.OwnProfile, bool, error) {
	b.viewer, b.changes = userID, changes
	return profile.OwnProfile{UserID: userID, State: "COMPLETE"}, b.created, b.err
}

func (b *testProfileBackend) UpdateOwnProfile(_ context.Context, userID string, changes profile.Changes) (profile.OwnProfile, error) {
	b.viewer, b.changes = userID, changes
	return profile.OwnProfile{UserID: userID, State: "COMPLETE"}, b.err
}

func (b *testProfileBackend) UpdatePrivacy(_ context.Context, userID string, changes profile.PrivacyChanges) (profile.Privacy, error) {
	b.viewer, b.privacyChanges = userID, changes
	return profile.Privacy{DiscoveryEnabled: true, ShowAcademicGroup: false}, b.err
}

func (b *testProfileBackend) RemoveAvatar(_ context.Context, userID string) error {
	b.viewer, b.removed = userID, true
	return b.err
}
