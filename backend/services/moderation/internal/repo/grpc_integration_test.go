//go:build integration

package repo_test

import (
	"context"
	"errors"
	"net"
	"testing"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/proto"

	pb "github.com/lasagna67/mirea-match/backend/api/gen/moderation/v1"
	handler "github.com/lasagna67/mirea-match/backend/services/moderation/internal/handler/grpc"
	"github.com/lasagna67/mirea-match/backend/services/moderation/internal/service"
)

func testGRPCReportLifecycle(t *testing.T, db *testDatabase) {
	listener := bufconn.Listen(1 << 20)
	server := grpc.NewServer()
	pb.RegisterModerationServiceServer(server, handler.New(service.New(db)))
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	t.Cleanup(func() {
		server.Stop()
		_ = listener.Close()
		if err := <-done; err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			t.Errorf("serve gRPC: %v", err)
		}
	})

	conn, err := grpc.NewClient("passthrough:///moderation",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return listener.DialContext(ctx)
		}),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := conn.Close(); err != nil {
			t.Error(err)
		}
	})
	client := pb.NewModerationServiceClient(conn)
	ctx := t.Context()

	request := &pb.CreateReportRequest{
		ReporterUserId: uuid.NewString(), TargetUserId: uuid.NewString(), ReasonCode: "spam", Description: "details",
	}
	created, err := client.CreateReport(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	id, err := uuid.Parse(created.GetReportId())
	if err != nil || id == uuid.Nil || created.GetStatus() != pb.ReportStatus_REPORT_STATUS_OPEN || created.GetCreatedAt() == nil || !created.GetCreatedAt().IsValid() {
		t.Fatalf("invalid create response: %v", created)
	}

	getRequest := &pb.GetReportRequest{ReportId: id.String()}
	want := &pb.Report{
		ReportId: id.String(), ReporterUserId: request.ReporterUserId, TargetUserId: request.TargetUserId,
		ReasonCode: request.ReasonCode, Description: request.Description, Status: pb.ReportStatus_REPORT_STATUS_OPEN,
		CreatedAt: created.CreatedAt, UpdatedAt: created.CreatedAt,
	}
	got, err := client.GetReport(ctx, getRequest)
	if err != nil || !proto.Equal(got.GetReport(), want) {
		t.Fatalf("get response = %v, %v; want %v", got, err, want)
	}
	listed, err := client.ListReports(ctx, &pb.ListReportsRequest{Status: pb.ReportStatus_REPORT_STATUS_OPEN, Limit: 1})
	if err != nil || !proto.Equal(listed, &pb.ListReportsResponse{Items: []*pb.Report{want}}) {
		t.Fatalf("list response = %v, %v; want one item %v", listed, err, want)
	}

	updateRequest := &pb.UpdateReportRequest{ReportId: id.String(), Status: pb.ReportStatus_REPORT_STATUS_RESOLVED}
	updated, err := client.UpdateReport(ctx, updateRequest)
	if err != nil {
		t.Fatal(err)
	}
	updatedAt := updated.GetReport().GetUpdatedAt()
	if updatedAt == nil || !updatedAt.IsValid() || updatedAt.AsTime().Before(want.CreatedAt.AsTime()) {
		t.Fatalf("invalid updated_at: %v", updatedAt)
	}
	want.Status, want.UpdatedAt = updateRequest.Status, updatedAt
	if !proto.Equal(updated.GetReport(), want) {
		t.Errorf("update response = %v, want %v", updated.GetReport(), want)
	}
	got, err = client.GetReport(ctx, getRequest)
	if err != nil || !proto.Equal(got.GetReport(), want) {
		t.Errorf("get after update = %v, %v; want %v", got, err, want)
	}

	t.Run("invalid request", func(t *testing.T) {
		if _, err := client.CreateReport(t.Context(), &pb.CreateReportRequest{}); status.Code(err) != codes.InvalidArgument {
			t.Errorf("create error = %v, want InvalidArgument", err)
		}
	})
	t.Run("forbidden transition", func(t *testing.T) {
		_, err := client.UpdateReport(t.Context(), &pb.UpdateReportRequest{ReportId: id.String(), Status: pb.ReportStatus_REPORT_STATUS_OPEN})
		if status.Code(err) != codes.FailedPrecondition {
			t.Errorf("update error = %v, want FailedPrecondition", err)
		}
	})
}
