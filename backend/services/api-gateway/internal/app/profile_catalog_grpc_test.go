package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	profilev1 "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/profile"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const catalogTermID = "cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc92"

func TestProfileCatalogOverGRPC(t *testing.T) {
	routes := newProfileRoutesOverGRPC(t, catalogGRPCServer{})

	for _, tt := range []struct {
		method, path, body string
		want               int
	}{
		{http.MethodGet, "/tags", "", http.StatusOK},
		{http.MethodGet, "/goals?q=Go&limit=5&cursor=a%2Bb&eventId=" + testEventID, "", http.StatusOK},
		{http.MethodPost, "/tags", `{"title":"Go","scope":"GLOBAL"}`, http.StatusCreated},
		{http.MethodPost, "/goals", `{"title":"Go","scope":"EVENT","eventId":"` + testEventID + `"}`, http.StatusOK},
	} {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/api/v1"+tt.path, strings.NewReader(tt.body))
			req.AddCookie(&http.Cookie{Name: "matcher_session", Value: "test-session"})
			req.Header.Set("X-CSRF-Token", "test-csrf")
			req.Header.Set("Content-Type", "application/json")
			res := httptest.NewRecorder()
			routes.ServeHTTP(res, req)
			if res.Code != tt.want {
				t.Fatalf("got %d, want %d: %s", res.Code, tt.want, res.Body)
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
				} else if len(page.Items) != 1 || page.Items[0].EventID != testEventID ||
					page.NextCursor == nil || *page.NextCursor != "next-page" {
					t.Fatalf("unexpected goals page: %s", res.Body)
				}
				return
			}
			var term profile.CatalogTerm
			if err := json.Unmarshal(res.Body.Bytes(), &term); err != nil {
				t.Fatal(err)
			}
			if term.ID != catalogTermID || term.Title != "Go" || term.Origin != "USER" ||
				(tt.path == "/tags" && (term.Scope != "GLOBAL" || term.EventID != "")) ||
				(tt.path == "/goals" && (term.Scope != "EVENT" || term.EventID != testEventID)) {
				t.Fatalf("unexpected catalog term: %s", res.Body)
			}
		})
	}
}

type catalogGRPCServer struct {
	profilev1.UnimplementedProfileServiceServer
}

func (catalogGRPCServer) ListCatalog(_ context.Context, req *profilev1.ListCatalogRequest) (*profilev1.ListCatalogResponse, error) {
	if req.UserId == eventActorID {
		switch req.Kind {
		case profilev1.CatalogKind_CATALOG_KIND_TAGS:
			if req.Limit == 20 && req.Query == "" && req.Cursor == "" && req.EventId == nil {
				return &profilev1.ListCatalogResponse{}, nil
			}
		case profilev1.CatalogKind_CATALOG_KIND_GOALS:
			if req.Limit == 5 && req.Query == "Go" && req.Cursor == "a+b" && req.GetEventId() == testEventID {
				next := "next-page"
				return &profilev1.ListCatalogResponse{
					Items:      []*profilev1.CatalogTerm{{Id: catalogTermID, Title: "Go", Scope: "EVENT", EventId: req.EventId}},
					NextCursor: &next,
				}, nil
			}
		}
	}
	return nil, status.Error(codes.InvalidArgument, "unexpected catalog query")
}

func (catalogGRPCServer) CreateCatalogTerm(_ context.Context, req *profilev1.CreateCatalogTermRequest) (*profilev1.CreateCatalogTermResponse, error) {
	term := &profilev1.CatalogTerm{Id: catalogTermID, Title: req.Title, Scope: req.Scope, EventId: req.EventId, Origin: "USER"}
	if req.UserId == eventActorID && req.Title == "Go" {
		switch req.Kind {
		case profilev1.CatalogKind_CATALOG_KIND_TAGS:
			if req.Scope == "GLOBAL" && req.EventId == nil {
				return &profilev1.CreateCatalogTermResponse{Term: term, Created: true}, nil
			}
		case profilev1.CatalogKind_CATALOG_KIND_GOALS:
			if req.Scope == "EVENT" && req.GetEventId() == testEventID {
				return &profilev1.CreateCatalogTermResponse{Term: term}, nil
			}
		}
	}
	return nil, status.Error(codes.InvalidArgument, "unexpected catalog term")
}
