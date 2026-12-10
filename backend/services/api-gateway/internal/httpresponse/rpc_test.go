package httpresponse

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/requestid"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/durationpb"
)

func TestRPCError(t *testing.T) {
	const privateMessage = "private upstream message"
	validation, err := status.New(codes.InvalidArgument, privateMessage).WithDetails(&errdetails.BadRequest{
		FieldViolations: []*errdetails.BadRequest_FieldViolation{{Field: "dateFrom", Description: privateMessage}},
	})
	if err != nil {
		t.Fatal(err)
	}
	rateLimit, err := status.New(codes.ResourceExhausted, privateMessage).WithDetails(&errdetails.RetryInfo{
		RetryDelay: durationpb.New(1500 * time.Millisecond),
	})
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name       string
		err        error
		allowed    int
		wantStatus int
		wantCode   string
		wantRetry  string
		wantField  string
	}{
		{"bad request", status.Error(codes.InvalidArgument, privateMessage), 400, 400, "BAD_REQUEST", "", ""},
		{"unauthenticated", status.Error(codes.Unauthenticated, privateMessage), 401, 401, "UNAUTHENTICATED", "", ""},
		{"forbidden", status.Error(codes.PermissionDenied, privateMessage), 403, 403, "FORBIDDEN", "", ""},
		{"not found", status.Error(codes.NotFound, privateMessage), 404, 404, "NOT_FOUND", "", ""},
		{"conflict", status.Error(codes.AlreadyExists, privateMessage), 409, 409, "CONFLICT", "", ""},
		{"invalid fields", validation.Err(), 422, 422, "VALIDATION_FAILED", "", "dateFrom"},
		{"invalid fields when only 400 is supported", validation.Err(), 400, 400, "BAD_REQUEST", "", ""},
		{"rate limit", rateLimit.Err(), 429, 429, "RATE_LIMITED", "2", ""},
		{"timeout", status.Error(codes.DeadlineExceeded, privateMessage), 503, 503, "SERVICE_UNAVAILABLE", "", ""},
		{"unavailable", status.Error(codes.Unavailable, privateMessage), 503, 503, "SERVICE_UNAVAILABLE", "", ""},
		{"unexpected status", status.Error(codes.NotFound, privateMessage), 400, 503, "SERVICE_UNAVAILABLE", "", ""},
		{"untyped error", errors.New(privateMessage), 503, 503, "SERVICE_UNAVAILABLE", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			route := requestid.Assign(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				RPCError(w, r, tt.err, tt.allowed)
			}))
			res := httptest.NewRecorder()
			route.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/events", nil))

			var body struct{ Error apiError }
			if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if res.Code != tt.wantStatus || body.Error.Code != tt.wantCode || body.Error.Message == privateMessage {
				t.Fatalf("unexpected status or response: %d %s", res.Code, res.Body)
			}
			if body.Error.RequestID == "" || body.Error.RequestID != res.Header().Get("X-Request-ID") {
				t.Fatalf("unexpected request ID: %s", res.Body)
			}
			if value := res.Header().Get("Retry-After"); value != tt.wantRetry {
				t.Fatalf("Retry-After = %q, want %q", value, tt.wantRetry)
			}
			fields := body.Error.Fields
			if tt.wantField != "" && (len(fields) != 1 || fields[0].Field != tt.wantField) {
				t.Fatalf("unexpected validation fields: %s", res.Body)
			}
			if tt.wantField == "" && len(fields) != 0 {
				t.Fatalf("unexpected validation fields: %s", res.Body)
			}
		})
	}
}

func TestJSONEncodingFailure(t *testing.T) {
	route := requestid.Assign(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		JSON(w, http.StatusOK, time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC))
	}))
	resp := httptest.NewRecorder()
	route.ServeHTTP(resp, httptest.NewRequest(http.MethodGet, "/api/v1/chats", nil))

	var body errorEnvelope
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if resp.Code != 503 || body.Error.Code != "SERVICE_UNAVAILABLE" ||
		body.Error.RequestID == "" || body.Error.RequestID != resp.Header().Get("X-Request-ID") {
		t.Fatalf("unexpected response: %d %s", resp.Code, resp.Body)
	}
}
