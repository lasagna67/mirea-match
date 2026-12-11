package profile_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/profile"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
)

const (
	settingsUserID = "d48b72dd-f191-4d2a-abb8-13213955e996"
	settingsCSRF   = "session-csrf-token"
)

func TestProfilePrivacy(t *testing.T) {
	tests := []struct {
		name, body, csrf string
		status           int
	}{
		{"explicit false", `{"showAcademicGroup":false}`, settingsCSRF, 200},
		{"missing CSRF", `{"showAcademicGroup":false}`, "", 403},
		{"null", `{"showAcademicGroup":null}`, settingsCSRF, 422},
		{"invalid access mode", `{"profileAccess":"EVERYONE"}`, settingsCSRF, 422},
		{"empty patch", `{}`, settingsCSRF, 422},
		{"unknown property", `{"userId":"someone else"}`, settingsCSRF, 400},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			backend := &testProfileBackend{}
			res := callProfileSettings(backend, http.MethodPatch, "/privacy", "application/json", tt.csrf, strings.NewReader(tt.body))
			if res.Code != tt.status {
				t.Fatalf("status = %d, want %d, response = %s", res.Code, tt.status, res.Body)
			}
			if tt.status != 200 {
				if backend.viewer != "" {
					t.Fatal("invalid request reached Profile")
				}
				return
			}
			got := backend.privacyChanges
			if backend.viewer != settingsUserID || got.ShowAcademicGroup == nil || *got.ShowAcademicGroup || got.DiscoveryEnabled != nil {
				t.Fatalf("unexpected privacy changes: %+v", got)
			}
		})
	}
}

func TestProfileAvatarRequestValidation(t *testing.T) {
	tests := []struct {
		name, method, path, body string
		contentType              string
		status                   int
	}{
		{"missing size", http.MethodPost, "/avatar/upload-url", `{}`, "application/json", 422},
		{"null size", http.MethodPost, "/avatar/upload-url", `{"sizeBytes":null}`, "application/json", 422},
		{"zero size", http.MethodPost, "/avatar/upload-url", `{"sizeBytes":0}`, "application/json", 422},
		{"oversize", http.MethodPost, "/avatar/upload-url", `{"sizeBytes":10485761}`, "application/json", 422},
		{"non-integer size", http.MethodPost, "/avatar/upload-url", `{"sizeBytes":1.5}`, "application/json", 400},
		{"extra field", http.MethodPost, "/avatar/upload-url", `{"sizeBytes":1,"userId":"someone else"}`, "application/json", 400},
		{"empty key", http.MethodPut, "/avatar", `{"objectKey":""}`, "application/json", 422},
		{"numeric key", http.MethodPut, "/avatar", `{"objectKey":42}`, "application/json", 400},
		{"duplicate key", http.MethodPut, "/avatar", `{"objectKey":"one","objectKey":"two"}`, "application/json", 400},
		{"multipart", http.MethodPut, "/avatar", "file content", "multipart/form-data; boundary=example", 400},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := callProfileSettings(&testProfileBackend{}, tt.method, tt.path, tt.contentType, settingsCSRF, strings.NewReader(tt.body))
			if res.Code != tt.status {
				t.Fatalf("status = %d, want %d, response = %s", res.Code, tt.status, res.Body)
			}
		})
	}
}

func TestProfileAvatarDelete(t *testing.T) {
	backend := &testProfileBackend{}
	res := callProfileSettings(backend, http.MethodDelete, "/avatar", "", settingsCSRF, nil)
	if res.Code != http.StatusNoContent || res.Body.Len() != 0 || !backend.removed || backend.viewer != settingsUserID {
		t.Fatalf("unexpected avatar deletion: %d %s", res.Code, res.Body)
	}
}

func callProfileSettings(backend *testProfileBackend, method, path, contentType, csrf string, body io.Reader) *httptest.ResponseRecorder {
	routes := profileRoutes(profile.Handler{Profile: backend, Avatar: backend}, middleware.Session{UserID: settingsUserID, CSRFToken: settingsCSRF})
	req := httptest.NewRequest(method, "/api/v1/me/profile"+path, body)
	req.AddCookie(&http.Cookie{Name: "matcher_session", Value: "access"})
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if csrf != "" {
		req.Header.Set("X-CSRF-Token", csrf)
	}
	res := httptest.NewRecorder()
	routes.ServeHTTP(res, req)
	return res
}
