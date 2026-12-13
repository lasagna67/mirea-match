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

const catalogEventID = "692eb923-518b-4b6a-9c44-71ac6727497e"

func TestCatalogLists(t *testing.T) {
	tests := []struct {
		name, path string
		kind       profile.CatalogKind
		query      profile.CatalogQuery
		err        error
		wantStatus int
	}{
		{"default tags", "/tags", profile.CatalogTags, profile.CatalogQuery{Limit: 20}, nil, 200},
		{"typed tag search", "/tags?q=pythno&type=SKILL", profile.CatalogTags,
			profile.CatalogQuery{Query: "pythno", Limit: 20, Type: "SKILL"}, nil, 200},
		{"repeated tag type", "/tags?type=SKILL&type=INTEREST", "", profile.CatalogQuery{}, nil, 400},
		{"type on goals", "/goals?type=SKILL", "", profile.CatalogQuery{}, nil, 400},
		{"filtered goals", "/goals?q=Go&cursor=a%2Bb&limit=5", profile.CatalogGoals,
			profile.CatalogQuery{Query: "Go", Cursor: "a+b", Limit: 5}, nil, 200},
		{"goals reject eventId", "/goals?eventId=" + catalogEventID, "", profile.CatalogQuery{}, nil, 400},
		{"bad limit", "/tags?limit=101", "", profile.CatalogQuery{}, nil, 400},
		{"repeated parameter", "/tags?q=Go&q=Python", "", profile.CatalogQuery{}, nil, 400},
		{"malformed event ID", "/tags?eventId=wrong", "", profile.CatalogQuery{}, nil, 400},
		{"unknown event", "/tags?eventId=" + catalogEventID, profile.CatalogTags, profile.CatalogQuery{EventID: catalogEventID, Limit: 20},
			status.Error(codes.NotFound, "unknown event"), 404},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			backend := &testCatalogBackend{err: tt.err}
			resp := callCatalog(backend, http.MethodGet, tt.path, "", "", true, "STUDENT")
			if resp.Code != tt.wantStatus || backend.kind != tt.kind || backend.query != tt.query {
				t.Fatalf("status = %d, kind = %q, query = %+v, response = %s", resp.Code, backend.kind, backend.query, resp.Body)
			}
			if tt.kind != "" && backend.userID != settingsUserID {
				t.Fatalf("unexpected viewer ID: %q", backend.userID)
			}
			if resp.Code == 200 {
				var body map[string]json.RawMessage
				if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
					t.Fatal(err)
				}
				if string(body["items"]) != "[]" || string(body["nextCursor"]) != "null" {
					t.Fatalf("unexpected page: %s", resp.Body)
				}
			}
		})
	}
}

func TestCatalogCreates(t *testing.T) {
	tests := []struct {
		name, path, body, csrf string
		session, created       bool
		kind                   profile.CatalogKind
		wantStatus             int
	}{
		{"new tag", "/tags", `{"title":"Go","scope":"GLOBAL","type":"SKILL"}`, settingsCSRF, true, true, profile.CatalogTags, 201},
		{"existing global goal", "/goals", `{"title":"Команда","scope":"GLOBAL"}`, settingsCSRF,
			true, false, profile.CatalogGoals, 200},
		{"existing event tag", "/tags", `{"title":"Go","scope":"EVENT","eventId":"` + catalogEventID + `","type":"SKILL"}`, settingsCSRF,
			true, false, profile.CatalogTags, 200},
		{"missing CSRF", "/tags", `{"title":"Go","scope":"GLOBAL"}`, "", true, false, "", 403},
		{"missing session", "/goals", `{"title":"Go","scope":"GLOBAL"}`, settingsCSRF, false, false, "", 401},
		{"tag requires type", "/tags", `{"title":"Go","scope":"GLOBAL"}`, settingsCSRF, true, false, "", 422},
		{"unknown tag type", "/tags", `{"title":"Go","scope":"GLOBAL","type":"OTHER"}`, settingsCSRF, true, false, "", 422},
		{"goal rejects type", "/goals", `{"title":"Go","scope":"GLOBAL","type":"SKILL"}`, settingsCSRF, true, false, "", 400},
		{"EVENT tag requires eventId", "/tags", `{"title":"Go","scope":"EVENT","type":"SKILL"}`, settingsCSRF, true, false, "", 422},
		{"goal rejects EVENT scope", "/goals", `{"title":"Go","scope":"EVENT"}`, settingsCSRF, true, false, "", 422},
		{"goal rejects eventId", "/goals", `{"title":"Go","scope":"EVENT","eventId":"` + catalogEventID + `"}`, settingsCSRF, true, false, "", 422},
		{"goal rejects null eventId", "/goals", `{"title":"Go","scope":"GLOBAL","eventId":null}`, settingsCSRF, true, false, "", 422},
		{"GLOBAL rejects eventId", "/tags", `{"title":"Go","scope":"GLOBAL","eventId":"` + catalogEventID + `"}`, settingsCSRF, true, false, "", 422},
		{"unexpected field", "/tags", `{"title":"Go","scope":"GLOBAL","userId":"someone else"}`, settingsCSRF, true, false, "", 400},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			backend := &testCatalogBackend{created: tt.created}
			resp := callCatalog(backend, http.MethodPost, tt.path, tt.body, tt.csrf, tt.session, "ADMIN")
			if resp.Code != tt.wantStatus || backend.kind != tt.kind {
				t.Fatalf("status = %d, kind = %q, response = %s", resp.Code, backend.kind, resp.Body)
			}
			if tt.kind == "" {
				return
			}
			if backend.userID != settingsUserID {
				t.Fatalf("unexpected creator ID: %q", backend.userID)
			}
			var term profile.CatalogTerm
			if err := json.Unmarshal(resp.Body.Bytes(), &term); err != nil {
				t.Fatal(err)
			}
			if term.ID == "" || term.Title != backend.input.Title || term.Scope != backend.input.Scope {
				t.Fatalf("unexpected term: %s", resp.Body)
			}
			if tt.kind == profile.CatalogTags && (backend.input.Type == nil || *backend.input.Type != "SKILL" || term.Type != "SKILL") {
				t.Fatalf("tag type was lost: %+v, response = %s", backend.input, resp.Body)
			}
			if term.Scope == "EVENT" && (backend.input.EventID == nil || *backend.input.EventID != catalogEventID ||
				term.EventID != catalogEventID) {
				t.Fatalf("event context was lost: %+v, response = %s", backend.input, resp.Body)
			}
			if tt.kind == profile.CatalogGoals && (term.Scope != "GLOBAL" || backend.input.EventID != nil || term.EventID != "") {
				t.Fatalf("unexpected goal scope: %+v, response = %s", backend.input, resp.Body)
			}
		})
	}
}

func TestCatalogCreatesRequireAdmin(t *testing.T) {
	for _, path := range []string{"/tags", "/goals"} {
		for _, role := range []string{"STUDENT", "TEACHER"} {
			backend := &testCatalogBackend{}
			resp := callCatalog(backend, http.MethodPost, path, `{"title":"Go","scope":"GLOBAL","role":"ADMIN"}`, settingsCSRF, true, role)
			if resp.Code != http.StatusForbidden || backend.userID != "" {
				t.Errorf("POST %s as %s returned %d and reached backend for %q", path, role, resp.Code, backend.userID)
			}
		}
	}
}

func callCatalog(backend profile.CatalogBackend, method, path, body, csrf string, session bool, role string) *httptest.ResponseRecorder {
	handler := profileRoutes(profile.Handler{Catalog: backend, CheckCatalogEvent: func(context.Context, string, string) error { return nil }},
		middleware.Session{UserID: settingsUserID, CSRFToken: settingsCSRF, Roles: []string{role}})
	req := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body))
	if session {
		req.AddCookie(&http.Cookie{Name: middleware.AccessCookieName, Value: "access"})
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if csrf != "" {
		req.Header.Set("X-CSRF-Token", csrf)
	}
	resp := httptest.NewRecorder()
	handler.ServeHTTP(resp, req)
	return resp
}

type testCatalogBackend struct {
	userID  string
	kind    profile.CatalogKind
	query   profile.CatalogQuery
	input   profile.CatalogTermInput
	err     error
	created bool
}

func (b *testCatalogBackend) ListCatalog(_ context.Context, userID string, kind profile.CatalogKind, query profile.CatalogQuery) (profile.CatalogPage, error) {
	b.userID, b.kind, b.query = userID, kind, query
	return profile.CatalogPage{}, b.err
}

func (b *testCatalogBackend) CreateCatalogTerm(_ context.Context, userID string, kind profile.CatalogKind, input profile.CatalogTermInput) (profile.CatalogTerm, bool, error) {
	b.userID, b.kind, b.input = userID, kind, input
	result := profile.CatalogTerm{ID: "cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc92", Title: input.Title, Scope: input.Scope}
	if input.Type != nil {
		result.Type = *input.Type
	}
	if input.EventID != nil {
		result.EventID = *input.EventID
	}
	return result, b.created, b.err
}
