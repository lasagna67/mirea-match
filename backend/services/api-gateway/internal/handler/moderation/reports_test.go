package moderation_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/moderation"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	viewerID = "d48b72dd-f191-4d2a-abb8-13213955e996"
	targetID = "f48b72dd-f191-4d2a-abb8-13213955e997"
	reportID = "cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc94"
)

func TestModerationRoutes(t *testing.T) {
	const reportBody = `{"targetUserId":"` + targetID + `","reasonCode":"spam","description":"Нежелательные сообщения"}`
	const list = "/api/v1/admin/reports"
	const item = list + "/" + reportID
	const update = `{"status":"RESOLVED","resolutionNote":"Проверено"}`
	tests := []struct {
		name, method, path, body, role string
		csrf                           bool
		err                            error
		status                         int
		call                           string
	}{
		{"student submits report", "POST", "/api/v1/reports", reportBody, "STUDENT", true, nil, 201, "create"},
		{"escaped description of 1000 characters", "POST", "/api/v1/reports",
			strings.Replace(reportBody, "Нежелательные сообщения", strings.Repeat(`\uD83D\uDE00`, 1000), 1),
			"STUDENT", true, nil, 201, "create"},
		{"escaped description of 1001 characters", "POST", "/api/v1/reports",
			strings.Replace(reportBody, "Нежелательные сообщения", strings.Repeat(`\uD83D\uDE00`, 1001), 1),
			"STUDENT", true, nil, 422, ""},
		{"report without CSRF", "POST", "/api/v1/reports", reportBody, "STUDENT", false, nil, 403, ""},
		{"invalid reason", "POST", "/api/v1/reports", strings.Replace(reportBody, "spam", "bad reason", 1), "STUDENT", true, nil, 422, ""},
		{"client cannot set reporter", "POST", "/api/v1/reports", strings.Replace(reportBody, "{", `{"reporterUserId":"untrusted",`, 1),
			"STUDENT", true, nil, 400, ""},
		{"admin list", "GET", list + "?status=OPEN&cursor=next%2Bpage&limit=5", "", "ADMIN", false, nil, 200, "list"},
		{"student cannot list", "GET", list, "", "STUDENT", false, nil, 403, ""},
		{"invalid filter", "GET", list + "?status=UNKNOWN", "", "ADMIN", false, nil, 400, ""},
		{"admin detail", "GET", item, "", "ADMIN", false, nil, 200, "get"},
		{"student cannot read detail", "GET", item, "", "STUDENT", false, nil, 403, ""},
		{"missing report", "GET", item, "", "ADMIN", false, status.Error(codes.NotFound, "missing"), 404, "get"},
		{"admin updates status", "PATCH", item, update, "ADMIN", true, nil, 200, "update"},
		{"admin update without CSRF", "PATCH", item, update, "ADMIN", false, nil, 403, ""},
		{"student cannot change status", "PATCH", item, update, "STUDENT", true, nil, 403, ""},
		{"invalid status", "PATCH", item, `{"status":"UNKNOWN"}`, "ADMIN", true, nil, 422, ""},
		{"forbidden transition", "PATCH", item, update, "ADMIN", true, status.Error(codes.FailedPrecondition, "terminal state"),
			409, "update"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			backend := &fakeBackend{err: tt.err}
			mux := http.NewServeMux()
			moderation.Handler{Backend: backend}.RegisterRoutes(mux)
			handler := middleware.RequireSession(func(context.Context, string) (middleware.Session, error) {
				return middleware.Session{UserID: viewerID, Roles: []string{tt.role}, CSRFToken: "test-csrf"}, nil
			}, mux)
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			req.AddCookie(&http.Cookie{Name: middleware.AccessCookieName, Value: "access"})
			req.Header.Set("X-Role", "ADMIN")
			if tt.body != "" {
				req.Header.Set("Content-Type", "application/json")
			}
			if tt.csrf {
				req.Header.Set("X-CSRF-Token", "test-csrf")
			}
			resp := httptest.NewRecorder()
			handler.ServeHTTP(resp, req)
			if resp.Code != tt.status || backend.call != tt.call {
				t.Fatalf("status = %d, backend call = %q, response = %s", resp.Code, backend.call, resp.Body)
			}
			if tt.call != "" && backend.actor != viewerID {
				t.Fatalf("unexpected actor: %q", backend.actor)
			}
			if tt.status != 200 && tt.status != 201 {
				return
			}
			var body map[string]json.RawMessage
			if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			switch tt.call {
			case "create":
				if len(body) != 3 || string(body["reportId"]) != `"`+reportID+`"` ||
					backend.input.TargetUserID != targetID || backend.input.ReasonCode != "spam" || backend.input.Description == nil {
					t.Fatalf("unexpected receipt or request: %s", resp.Body)
				}
			case "list":
				want := moderation.ReportQuery{Status: "OPEN", Pagination: httpinput.Pagination{Cursor: "next+page", Limit: 5}}
				if backend.query != want || string(body["items"]) != "[]" || string(body["nextCursor"]) != "null" {
					t.Fatalf("unexpected queue: %+v, %s", backend.query, resp.Body)
				}
			case "get":
				if backend.reportID != reportID || string(body["targetUserId"]) != `"`+targetID+`"` ||
					string(body["createdAt"]) != `"2026-12-09T10:00:00Z"` {
					t.Fatalf("unexpected report: %s", resp.Body)
				}
			case "update":
				if backend.reportID != reportID || backend.update.Status != "RESOLVED" || backend.update.ResolutionNote == nil ||
					*backend.update.ResolutionNote != "Проверено" || string(body["status"]) != `"RESOLVED"` {
					t.Fatalf("unexpected transition: %+v, %s", backend.update, resp.Body)
				}
			}
		})
	}
}

func TestReportRateLimitUsesSessionUser(t *testing.T) {
	const valid = `{"targetUserId":"` + targetID + `","reasonCode":"spam"}`
	const otherViewerID = "9d8b72dd-f191-4d2a-abb8-13213955e996"
	backend := &fakeBackend{}
	mux := http.NewServeMux()
	moderation.Handler{Backend: backend}.RegisterRoutes(mux)
	handler := middleware.RequireSession(func(_ context.Context, token string) (middleware.Session, error) {
		userID := viewerID
		switch token {
		case "new-session":
			userID = strings.ToUpper(viewerID)
		case "other-session":
			userID = otherViewerID
		}
		return middleware.Session{UserID: userID, CSRFToken: "test-csrf"}, nil
	}, mux)
	submit := func(token, body, csrf string, want int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/reports", strings.NewReader(body))
		req.AddCookie(&http.Cookie{Name: middleware.AccessCookieName, Value: token})
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-CSRF-Token", csrf)
		req.Header.Set("X-User-ID", otherViewerID)
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != want {
			t.Fatalf("status = %d, want %d, response = %s", res.Code, want, res.Body)
		}
		return res
	}

	submit("session", `{`, "test-csrf", http.StatusBadRequest)
	submit("session", `{"targetUserId":"invalid","reasonCode":"spam"}`, "test-csrf", http.StatusUnprocessableEntity)
	submit("session", valid, "", http.StatusForbidden)

	backend.err = status.Error(codes.Unavailable, "upstream unavailable")
	submit("session", valid, "test-csrf", http.StatusServiceUnavailable)
	backend.err = nil
	for range 4 {
		submit("session", valid, "test-csrf", http.StatusCreated)
	}
	if backend.actor != viewerID || backend.createCount != 5 {
		t.Fatalf("unexpected reporter %q or attempts %d", backend.actor, backend.createCount)
	}

	res := submit("session", valid, "test-csrf", http.StatusTooManyRequests)
	retry, err := strconv.Atoi(res.Header().Get("Retry-After"))
	if err != nil || retry < 1 || retry > 3600 || !strings.Contains(res.Body.String(), `"code":"RATE_LIMITED"`) {
		t.Fatalf("unexpected rate limit response: %v %s", res.Header(), res.Body)
	}
	submit("new-session", valid, "test-csrf", http.StatusTooManyRequests)
	if backend.createCount != 5 {
		t.Fatalf("rate-limited requests reached Moderation: %d calls", backend.createCount)
	}

	submit("other-session", valid, "test-csrf", http.StatusCreated)
	if backend.actor != otherViewerID || backend.createCount != 6 {
		t.Fatalf("second reporter should have an independent quota, got %q and %d calls", backend.actor, backend.createCount)
	}
}

type fakeBackend struct {
	call, actor, reportID string
	input                 moderation.CreateReportInput
	query                 moderation.ReportQuery
	update                moderation.UpdateStatusInput
	err                   error
	createCount           int
}

func (b *fakeBackend) CreateReport(_ context.Context, reporterID string, input moderation.CreateReportInput) (moderation.ReportReceipt, error) {
	b.createCount++
	b.call, b.actor, b.input = "create", reporterID, input
	return newReport().ReportReceipt, b.err
}

func (b *fakeBackend) ListReports(_ context.Context, adminID string, query moderation.ReportQuery) (moderation.ReportPage, error) {
	b.call, b.actor, b.query = "list", adminID, query
	return moderation.ReportPage{}, b.err
}

func (b *fakeBackend) GetReport(_ context.Context, adminID, id string) (moderation.AdminReport, error) {
	b.call, b.actor, b.reportID = "get", adminID, id
	return newReport(), b.err
}

func (b *fakeBackend) UpdateReportStatus(_ context.Context, adminID, id string, input moderation.UpdateStatusInput) (moderation.AdminReport, error) {
	b.call, b.actor, b.reportID, b.update = "update", adminID, id, input
	report := newReport()
	report.Status = input.Status
	return report, b.err
}

func newReport() moderation.AdminReport {
	return moderation.AdminReport{
		ReportReceipt: moderation.ReportReceipt{
			ReportID: reportID, Status: "OPEN", CreatedAt: time.Date(2026, 12, 9, 13, 0, 0, 0, time.FixedZone("MSK", 3*60*60)),
		},
		ReporterUserID: viewerID,
		TargetUserID:   targetID,
		ReasonCode:     "spam",
	}
}
