package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	profilev1 "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/profile"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const catalogTermID = "cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc92"

func TestProfileCatalogOverGRPC(t *testing.T) {
	routes := newProfileRoutesOverGRPC(t, catalogGRPCServer{}, &testEventServer{})

	for _, tt := range []struct {
		method, path, body string
		want               int
	}{
		{http.MethodGet, "/tags", "", http.StatusOK},
		{http.MethodGet, "/tags?q=pythno&type=SKILL", "", http.StatusOK},
		{http.MethodGet, "/tags?eventId=" + catalogTermID, "", http.StatusNotFound},
		{http.MethodGet, "/tags?eventId=" + testEventID, "", http.StatusOK},
		{http.MethodGet, "/goals?q=Go&limit=5&cursor=a%2Bb", "", http.StatusOK},
		{http.MethodGet, "/goals?q=Rust&limit=5&cursor=a%2Bb", "", http.StatusBadRequest},
		{http.MethodGet, "/goals?eventId=" + testEventID, "", http.StatusBadRequest},
		{http.MethodPost, "/tags", `{"title":" Go ","scope":"GLOBAL","type":"SKILL"}`, http.StatusCreated},
		{http.MethodPost, "/tags", `{"title":"Go","scope":"EVENT","type":"SKILL","eventId":"` + testEventID + `"}`, http.StatusOK},
		{http.MethodPost, "/tags", `{"title":"Go","scope":"EVENT","type":"SKILL","eventId":"` + catalogTermID + `"}`, http.StatusNotFound},
		{http.MethodPost, "/goals", `{"title":"Go","scope":"GLOBAL"}`, http.StatusOK},
		{http.MethodPost, "/goals", `{"title":"Go","scope":"EVENT","eventId":"` + testEventID + `"}`, http.StatusUnprocessableEntity},
	} {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/api/v1"+tt.path, strings.NewReader(tt.body))
			session := "test-session"
			if tt.method == http.MethodPost {
				session = "ADMIN"
			}
			req.AddCookie(&http.Cookie{Name: "matcher_session", Value: session})
			req.Header.Set("X-CSRF-Token", "test-csrf")
			req.Header.Set("Content-Type", "application/json")
			res := httptest.NewRecorder()
			routes.ServeHTTP(res, req)
			if res.Code != tt.want {
				t.Fatalf("got %d, want %d: %s", res.Code, tt.want, res.Body)
			}
			if tt.want >= http.StatusBadRequest {
				return
			}
			if tt.method == http.MethodGet {
				var page profile.CatalogPage
				if err := json.Unmarshal(res.Body.Bytes(), &page); err != nil {
					t.Fatal(err)
				}
				if tt.path == "/tags" {
					if page.Items == nil || len(page.Items) != 0 || page.NextCursor != nil {
						t.Fatalf("unexpected empty page: %s", res.Body)
					}
				} else if tt.path == "/tags?eventId="+testEventID {
					if len(page.Items) != 1 || page.Items[0].Scope != "EVENT" || page.Items[0].EventID != testEventID {
						t.Fatalf("unexpected event tags page: %s", res.Body)
					}
				} else if strings.HasPrefix(tt.path, "/tags?") {
					if len(page.Items) != 1 || page.Items[0].Title != "Python" || page.Items[0].Type != "SKILL" {
						t.Fatalf("unexpected tag search result: %s", res.Body)
					}
				} else if len(page.Items) != 1 || page.Items[0].Scope != "GLOBAL" || page.Items[0].EventID != "" ||
					page.NextCursor == nil || *page.NextCursor != "next-page" {
					t.Fatalf("unexpected goals page: %s", res.Body)
				}
				return
			}
			var term profile.CatalogTerm
			if err := json.Unmarshal(res.Body.Bytes(), &term); err != nil {
				t.Fatal(err)
			}
			if term.ID != catalogTermID || term.Title != "Go" || term.Origin != "SYSTEM" ||
				(tt.path == "/tags" && term.Type != "SKILL") ||
				(tt.path == "/tags" && tt.want == http.StatusOK && (term.Scope != "EVENT" || term.EventID != testEventID)) ||
				(tt.path == "/tags" && tt.want == http.StatusCreated && (term.Scope != "GLOBAL" || term.EventID != "")) ||
				(tt.path == "/goals" && (term.Scope != "GLOBAL" || term.EventID != "" || term.Type != "")) {
				t.Fatalf("unexpected catalog term: %s", res.Body)
			}
		})
	}
}

func TestCatalogWriteLimitBeforeUpstreamCalls(t *testing.T) {
	routes := newProfileRoutesOverGRPC(t, catalogGRPCServer{}, &testEventServer{})
	post := func(path, body, csrf string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/v1"+path, strings.NewReader(body))
		req.AddCookie(&http.Cookie{Name: "matcher_session", Value: "ADMIN"})
		req.Header.Set("X-CSRF-Token", csrf)
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()
		routes.ServeHTTP(res, req)
		return res
	}
	const tag = `{"title":"Go","scope":"GLOBAL","type":"SKILL"}`
	if got := post("/tags", tag, ""); got.Code != http.StatusForbidden {
		t.Fatalf("unexpected status without CSRF: %d", got.Code)
	}
	for i := range 50 {
		if got := post("/tags", tag, "test-csrf"); got.Code != http.StatusCreated {
			t.Fatalf("write %d: %d %s", i+1, got.Code, got.Body)
		}
	}
	blocked := post("/goals", `{"title":"Go","scope":"GLOBAL"}`, "test-csrf")
	wait, err := strconv.Atoi(blocked.Header().Get("Retry-After"))
	if blocked.Code != http.StatusTooManyRequests || err != nil || wait < 1 || wait > 60 {
		t.Fatalf("expected shared limit before Profile: %d %v %s", blocked.Code, blocked.Header(), blocked.Body)
	}
}

type catalogGRPCServer struct {
	profilev1.UnimplementedProfileServiceServer
}

func (catalogGRPCServer) ListCatalog(_ context.Context, req *profilev1.ListCatalogRequest) (*profilev1.ListCatalogResponse, error) {
	if req.UserId == eventActorID {
		switch req.Kind {
		case profilev1.CatalogKind_CATALOG_KIND_TAGS:
			if req.Limit == 20 && req.Query == "" && req.Cursor == "" && req.EventId == nil && req.TagType == "" {
				return &profilev1.ListCatalogResponse{}, nil
			}
			if req.Limit == 20 && req.Query == "pythno" && req.TagType == "SKILL" {
				return &profilev1.ListCatalogResponse{Items: []*profilev1.CatalogTerm{
					{Id: catalogTermID, Title: "Python", Scope: "GLOBAL", TagType: "SKILL"},
				}}, nil
			}
			if req.GetEventId() == testEventID {
				return &profilev1.ListCatalogResponse{Items: []*profilev1.CatalogTerm{
					{Id: catalogTermID, Title: "Go", Scope: "EVENT", EventId: req.EventId, TagType: "SKILL"},
				}}, nil
			}
		case profilev1.CatalogKind_CATALOG_KIND_GOALS:
			if req.Limit == 5 && req.Query == "Go" && req.Cursor == "a+b" && req.EventId == nil {
				next := "next-page"
				return &profilev1.ListCatalogResponse{
					Items:      []*profilev1.CatalogTerm{{Id: catalogTermID, Title: "Go", Scope: "GLOBAL"}},
					NextCursor: &next,
				}, nil
			}
		}
	}
	return nil, status.Error(codes.InvalidArgument, "unexpected catalog query")
}

func (catalogGRPCServer) CreateCatalogTerm(_ context.Context, req *profilev1.CreateCatalogTermRequest) (*profilev1.CreateCatalogTermResponse, error) {
	term := &profilev1.CatalogTerm{Id: catalogTermID, Title: req.Title, Scope: req.Scope, EventId: req.EventId, Origin: "SYSTEM", TagType: req.GetTagType()}
	if req.UserId == eventActorID && req.GetRole() == "ADMIN" && req.Title == "Go" {
		switch req.Kind {
		case profilev1.CatalogKind_CATALOG_KIND_TAGS:
			if req.Scope == "GLOBAL" && req.EventId == nil && req.GetTagType() == "SKILL" {
				return &profilev1.CreateCatalogTermResponse{Term: term, Created: true}, nil
			}
			if req.Scope == "EVENT" && req.GetEventId() == testEventID && req.GetTagType() == "SKILL" {
				return &profilev1.CreateCatalogTermResponse{Term: term}, nil
			}
		case profilev1.CatalogKind_CATALOG_KIND_GOALS:
			if req.Scope == "GLOBAL" && req.EventId == nil && req.TagType == nil {
				return &profilev1.CreateCatalogTermResponse{Term: term}, nil
			}
		}
	}
	return nil, status.Error(codes.InvalidArgument, "unexpected catalog term")
}
