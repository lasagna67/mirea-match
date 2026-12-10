package event_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/event"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/requestid"
)

func TestListEvents(t *testing.T) {
	const from = "/api/v1/events"
	const tagOne = "cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc92"
	const tagTwo = "692eb923-518b-4b6a-9c44-71ac6727497e"
	tests := []struct {
		name        string
		url         string
		cookie      string
		status      int
		errorCode   string
		wantBackend bool
	}{
		{"filters", from + "?relation=joined&dateFrom=2027-01-01&dateTo=2027-02-01&limit=5&cursor=a%2Bb&tagId=" + tagOne + "&tagId=" + tagTwo + "&userId=untrusted", "valid", 200, "", true},
		{"default and empty page", from, "valid", 200, "", true},
		{"invalid range", from + "?dateFrom=2027-02-01&dateTo=2027-01-01", "valid", 400, "BAD_REQUEST", false},
		{"invalid date", from + "?dateTo=2027-02-29", "valid", 400, "BAD_REQUEST", false},
		{"duplicate filter", from + "?limit=5&limit=7", "valid", 400, "BAD_REQUEST", false},
		{"invalid relation", from + "?relation=other", "valid", 400, "BAD_REQUEST", false},
		{"repeated tag", from + "?tagId=" + tagOne + "&tagId=" + tagOne, "valid", 400, "BAD_REQUEST", false},
		{"no session", from, "", 401, "UNAUTHENTICATED", false},
		{"expired session", from, "expired", 401, "UNAUTHENTICATED", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			backendCalled := false
			var backendRequestID string
			verify := func(_ context.Context, token string) (middleware.Session, error) {
				if token == "valid" {
					return middleware.Session{UserID: "verified-user"}, nil
				}
				return middleware.Session{}, middleware.ErrInvalidSession
			}
			events := event.ListHandler{
				ListEvents: func(ctx context.Context, query event.ListQuery) (event.Page, error) {
					backendCalled = true
					backendRequestID = requestid.FromContext(ctx)
					if query.UserID != "verified-user" {
						t.Errorf("user ID = %q, want verified identity", query.UserID)
					}
					if tt.url == from {
						if query.Limit != 20 {
							t.Errorf("default limit = %d, want 20", query.Limit)
						}
						return event.Page{}, nil
					}
					if query.Relation != "joined" || query.DateFrom != "2027-01-01" || query.DateTo != "2027-02-01" ||
						query.Limit != 5 || query.Cursor != "a+b" || !slices.Equal(query.TagIDs, []string{tagOne, tagTwo}) {
						t.Errorf("unexpected filters: %+v", query)
					}
					return event.Page{Items: []event.Card{{
						EventID: tagTwo,
						Title:   "Хакатон",
						Date:    "2027-01-20",
						Organizer: event.UserPreview{
							UserID:      "d48b72dd-f191-4d2a-abb8-13213955e996",
							DisplayName: "Анна",
						},
						MemberCount: 1,
						Joined:      true,
					}}}, nil
				},
			}
			route := requestid.Assign(middleware.RequireSession(verify, events))
			req := httptest.NewRequest(http.MethodGet, tt.url, nil)
			req.Header.Set("X-Request-ID", "external-id")
			if tt.cookie != "" {
				req.AddCookie(&http.Cookie{Name: "matcher_session", Value: tt.cookie})
			}
			resp := httptest.NewRecorder()
			route.ServeHTTP(resp, req)
			if resp.Code != tt.status || backendCalled != tt.wantBackend {
				t.Fatalf("status = %d, backend called = %t, response = %s", resp.Code, backendCalled, resp.Body)
			}
			requestID := resp.Header().Get("X-Request-ID")
			if requestID == "" || requestID == "external-id" {
				t.Fatalf("expected a gateway-generated request ID, got %q", requestID)
			}
			if backendCalled && backendRequestID != requestID {
				t.Fatalf("backend request ID = %q, want %q", backendRequestID, requestID)
			}
			if tt.errorCode != "" {
				var body struct {
					Error struct {
						Code      string `json:"code"`
						RequestID string `json:"requestId"`
					} `json:"error"`
				}
				if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
					t.Fatal(err)
				}
				if body.Error.Code != tt.errorCode || body.Error.RequestID != requestID {
					t.Fatalf("unexpected API error: %s", resp.Body)
				}
				return
			}

			var body struct {
				Items []struct {
					EventID string `json:"eventId"`
					Joined  bool   `json:"joined"`
				} `json:"items"`
				NextCursor json.RawMessage `json:"nextCursor"`
			}
			if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body.Items == nil || string(body.NextCursor) != "null" {
				t.Fatalf("unexpected page: %s", resp.Body)
			}
			if tt.url == from && len(body.Items) != 0 {
				t.Fatalf("expected an empty page: %s", resp.Body)
			}
			if tt.url != from && (len(body.Items) != 1 || body.Items[0].EventID != tagTwo || !body.Items[0].Joined) {
				t.Fatalf("unexpected events: %s", resp.Body)
			}
		})
	}
}

func TestListEventsRejectsMalformedCard(t *testing.T) {
	events := event.ListHandler{
		ListEvents: func(context.Context, event.ListQuery) (event.Page, error) {
			return event.Page{Items: []event.Card{{
				EventID: "692eb923-518b-4b6a-9c44-71ac6727497e",
				Title:   "Хакатон",
				Date:    "2027-02-29",
				Organizer: event.UserPreview{
					UserID: "d48b72dd-f191-4d2a-abb8-13213955e996", DisplayName: "Анна",
				},
			}}}, nil
		},
	}
	resp := httptest.NewRecorder()
	events.ServeHTTP(resp, httptest.NewRequest(http.MethodGet, "/api/v1/events", nil))
	if resp.Code != http.StatusServiceUnavailable {
		t.Fatalf("unexpected response: %d %s", resp.Code, resp.Body)
	}
}
