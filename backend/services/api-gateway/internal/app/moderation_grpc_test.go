package app

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	moderationv1 "github.com/lasagna67/mirea-match/backend/api/gen/moderation/v1"
	"github.com/lasagna67/mirea-match/backend/pkg/logger"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/config"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/auth"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	moderationReportID = "cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc94"
	moderationTargetID = "f48b72dd-f191-4d2a-abb8-13213955e997"
	reportOpen         = moderationv1.ReportStatus_REPORT_STATUS_OPEN
	reportResolved     = moderationv1.ReportStatus_REPORT_STATUS_RESOLVED
)

func TestModerationOverGRPC(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	server := grpc.NewServer()
	upstream := &moderationGRPCServer{requestIDs: make(chan string, 1)}
	moderationv1.RegisterModerationServiceServer(server, upstream)
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(server.Stop)

	t.Setenv("API_GATEWAY_MODERATION_GRPC_ADDR", listener.Addr().String())
	cfg, err := config.ParseEnvConfig()
	if err != nil {
		t.Fatal(err)
	}
	log, err := logger.NewLogger(cfg.AppName, "error", "json", false)
	if err != nil {
		t.Fatal(err)
	}
	infra, err := NewInfra(*cfg, log)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := infra.Close(); err != nil {
			t.Error(err)
		}
	})
	infra.auth.Backend = moderationSessionAuth{}
	NewDelivery(infra)
	routes := infra.server.Mux()

	const adminReports = "/api/v1/admin/reports"
	const report = adminReports + "/" + moderationReportID
	for _, tt := range []struct {
		name, method, path, body, role string
		want                           int
		content                        string
	}{
		{"create", http.MethodPost, "/api/v1/reports",
			`{"targetUserId":"` + moderationTargetID + `","reasonCode":"spam","description":"Спам"}`,
			"STUDENT", 201, `"reportId":"` + moderationReportID + `"`},
		{"self report", http.MethodPost, "/api/v1/reports",
			`{"targetUserId":"` + eventActorID + `","reasonCode":"spam"}`, "STUDENT", 422, `"field":"targetUserId"`},
		{"unknown reason", http.MethodPost, "/api/v1/reports",
			`{"targetUserId":"` + moderationTargetID + `","reasonCode":"unknown_reason"}`, "STUDENT", 422, `"field":"reasonCode"`},
		{"malformed upstream request", http.MethodPost, "/api/v1/reports",
			`{"targetUserId":"00000000-0000-0000-0000-000000000000","reasonCode":"spam"}`, "STUDENT", 400, `"code":"BAD_REQUEST"`},
		{"list", http.MethodGet, adminReports + "?status=OPEN&cursor=first%2Bpage&limit=5",
			"", "ADMIN", 200, `"nextCursor":"second-page"`},
		{"load", http.MethodGet, report, "", "ADMIN", 200, `"description":"Спам"`},
		{"missing", http.MethodGet, adminReports + "/" + moderationTargetID, "", "ADMIN", 404, "NOT_FOUND"},
		{"student denied", http.MethodGet, report, "", "STUDENT", 403, "FORBIDDEN"},
		{"update", http.MethodPatch, report, `{"status":"RESOLVED"}`, "ADMIN", 200, `"status":"RESOLVED"`},
		{"invalid transition", http.MethodPatch, report, `{"status":"OPEN"}`, "ADMIN", 409, "CONFLICT"},
		{"unsupported note", http.MethodPatch, report, `{"status":"RESOLVED","resolutionNote":"Проверено"}`,
			"ADMIN", 422, `"field":"resolutionNote"`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			req.AddCookie(&http.Cookie{Name: middleware.AccessCookieName, Value: tt.role})
			req.Header.Set("X-CSRF-Token", "test-csrf")
			if tt.body != "" {
				req.Header.Set("Content-Type", "application/json")
			}
			res := httptest.NewRecorder()
			routes.ServeHTTP(res, req)
			if res.Code != tt.want || !strings.Contains(res.Body.String(), tt.content) {
				t.Fatalf("got %d %s, want %d with %q", res.Code, res.Body, tt.want, tt.content)
			}
			if tt.want == http.StatusCreated {
				if got := <-upstream.requestIDs; got != res.Header().Get("X-Request-ID") {
					t.Fatalf("unexpected gRPC request ID %q", got)
				}
			}
		})
	}
}

type moderationGRPCServer struct {
	moderationv1.UnimplementedModerationServiceServer
	requestIDs chan string
}

func (s *moderationGRPCServer) CreateReport(ctx context.Context, req *moderationv1.CreateReportRequest) (*moderationv1.CreateReportResponse, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	requestIDs := md.Get("x-request-id")
	_, deadline := ctx.Deadline()
	if !deadline || len(requestIDs) != 1 || req.GetReporterUserId() != eventActorID {
		return nil, status.Error(codes.Internal, "unexpected create report request")
	}
	switch {
	case req.GetTargetUserId() == eventActorID:
		return nil, status.Error(codes.InvalidArgument, "cannot report yourself")
	case req.GetTargetUserId() != moderationTargetID:
		return nil, status.Error(codes.InvalidArgument, "invalid report")
	case req.GetReasonCode() == "unknown_reason":
		return nil, status.Error(codes.InvalidArgument, "invalid report reason")
	case req.GetReasonCode() != "spam" || req.GetDescription() != "Спам":
		return nil, status.Error(codes.Internal, "unexpected report content")
	}
	s.requestIDs <- requestIDs[0]
	report := testModerationReport(reportOpen)
	return &moderationv1.CreateReportResponse{ReportId: report.GetReportId(), Status: report.GetStatus(), CreatedAt: report.GetCreatedAt()}, nil
}

func (*moderationGRPCServer) ListReports(_ context.Context, req *moderationv1.ListReportsRequest) (*moderationv1.ListReportsResponse, error) {
	if req.GetStatus() != reportOpen || req.GetCursor() != "first+page" || req.GetLimit() != 5 {
		return nil, status.Error(codes.Internal, "unexpected list reports request")
	}
	next := "second-page"
	return &moderationv1.ListReportsResponse{Items: []*moderationv1.Report{testModerationReport(reportOpen)}, NextCursor: &next}, nil
}

func (*moderationGRPCServer) GetReport(_ context.Context, req *moderationv1.GetReportRequest) (*moderationv1.GetReportResponse, error) {
	if req.GetReportId() != moderationReportID {
		return nil, status.Error(codes.NotFound, "report missing")
	}
	return &moderationv1.GetReportResponse{Report: testModerationReport(reportOpen)}, nil
}

func (*moderationGRPCServer) UpdateReport(_ context.Context, req *moderationv1.UpdateReportRequest) (*moderationv1.UpdateReportResponse, error) {
	if req.GetReportId() != moderationReportID {
		return nil, status.Error(codes.Internal, "unexpected report ID")
	}
	if req.GetStatus() != reportResolved {
		return nil, status.Error(codes.FailedPrecondition, "invalid report status transition")
	}
	return &moderationv1.UpdateReportResponse{Report: testModerationReport(reportResolved)}, nil
}

func testModerationReport(state moderationv1.ReportStatus) *moderationv1.Report {
	createdAt := timestamppb.New(time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC))
	return &moderationv1.Report{
		ReportId: moderationReportID, ReporterUserId: eventActorID, TargetUserId: moderationTargetID,
		ReasonCode: "spam", Description: "Спам", Status: state, CreatedAt: createdAt, UpdatedAt: createdAt,
	}
}

type moderationSessionAuth struct{ auth.Backend }

func (moderationSessionAuth) CurrentSession(_ context.Context, token string) (auth.SessionInfo, error) {
	return auth.SessionInfo{
		Account: auth.Account{
			UserID: eventActorID, Email: "reporter@example.org", Roles: []string{token}, ProfileState: "COMPLETE",
		},
		CSRFToken: "test-csrf", AccessExpiresIn: 60,
	}, nil
}
