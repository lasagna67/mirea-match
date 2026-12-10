package profile_test

import (
	"bytes"
	"image"
	"image/png"
	"io"
	"mime/multipart"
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

func TestProfileAvatarUpload(t *testing.T) {
	var pngImage bytes.Buffer
	if err := png.Encode(&pngImage, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	oversized := make([]byte, 10*1024*1024+1)
	copy(oversized, pngImage.Bytes())
	tests := []struct {
		name      string
		data      []byte
		extraPart bool
		csrf      string
		status    int
	}{
		{"real PNG despite filename", pngImage.Bytes(), false, settingsCSRF, 200},
		{"invalid image", []byte("not an image"), false, settingsCSRF, 422},
		{"oversized image", oversized, false, settingsCSRF, 422},
		{"extra field", pngImage.Bytes(), true, settingsCSRF, 400},
		{"missing CSRF", pngImage.Bytes(), false, "", 403},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			backend := &testProfileBackend{}
			var body bytes.Buffer
			form := multipart.NewWriter(&body)
			file, err := form.CreateFormFile("file", "avatar.jpg")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := file.Write(tt.data); err != nil {
				t.Fatal(err)
			}
			if tt.extraPart {
				if err := form.WriteField("extra", "field"); err != nil {
					t.Fatal(err)
				}
			}
			if err := form.Close(); err != nil {
				t.Fatal(err)
			}
			res := callProfileSettings(backend, http.MethodPut, "/avatar", form.FormDataContentType(), tt.csrf, &body)
			if res.Code != tt.status {
				t.Fatalf("status = %d, want %d, response = %s", res.Code, tt.status, res.Body)
			}
			if tt.status != 200 {
				if backend.viewer != "" {
					t.Fatal("invalid upload reached Profile")
				}
				return
			}
			if backend.viewer != settingsUserID || backend.avatar.ContentType != "image/png" ||
				!bytes.Equal(backend.avatar.Data, tt.data) || !strings.Contains(res.Body.String(), `"avatarUrl":"/media/avatars/example.png"`) {
				t.Fatalf("unexpected avatar upload or response: %s", res.Body)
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

func callProfileSettings(backend profile.Backend, method, path, contentType, csrf string, body io.Reader) *httptest.ResponseRecorder {
	routes := profileRoutes(backend, middleware.Session{UserID: settingsUserID, CSRFToken: settingsCSRF})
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
