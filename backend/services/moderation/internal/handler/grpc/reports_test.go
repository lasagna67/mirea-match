package grpc

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	pb "github.com/lasagna67/mirea-match/backend/api/gen/moderation/v1"
	"github.com/lasagna67/mirea-match/backend/services/moderation/internal/domain"
	"github.com/lasagna67/mirea-match/backend/services/moderation/internal/service"
)

type mockRepository struct {
	report                                domain.Report
	createErr, getErr, updateErr, listErr error
}

var _ service.Repository = (*mockRepository)(nil)

func (m mockRepository) CreateReport(context.Context, *domain.Report) (*domain.Report, error) {
	return &m.report, m.createErr
}

func (m mockRepository) GetReport(context.Context, uuid.UUID) (*domain.Report, error) {
	return &m.report, m.getErr
}

func (m mockRepository) UpdateReportStatus(_ context.Context, _ uuid.UUID, _, next domain.ReportStatus) (*domain.Report, error) {
	m.report.Status = next
	return &m.report, m.updateErr
}

func (m mockRepository) ListReports(context.Context, service.ListReportsParams) ([]*domain.Report, error) {
	return []*domain.Report{&m.report}, m.listErr
}

func TestHandlerReports(t *testing.T) {
	report, want := reportFixture()
	createReq := &pb.CreateReportRequest{ReporterUserId: want.ReporterUserId, TargetUserId: want.TargetUserId, ReasonCode: want.ReasonCode, Description: want.Description}
	getReq := &pb.GetReportRequest{ReportId: want.ReportId}
	updateReq := &pb.UpdateReportRequest{ReportId: want.ReportId, Status: protoReview}
	listReq := &pb.ListReportsRequest{}
	wantUpdated := proto.CloneOf(want)
	wantUpdated.Status = protoReview

	ctx := t.Context()
	create := func(req *pb.CreateReportRequest) func(*Handler) (proto.Message, error) {
		return func(h *Handler) (proto.Message, error) { return h.CreateReport(ctx, req) }
	}
	get := func(h *Handler) (proto.Message, error) { return h.GetReport(ctx, getReq) }
	update := func(h *Handler) (proto.Message, error) { return h.UpdateReport(ctx, updateReq) }
	list := func(h *Handler) (proto.Message, error) { return h.ListReports(ctx, listReq) }
	failure := errors.New("private database detail")

	for _, tc := range []struct {
		name      string
		call      func(*Handler) (proto.Message, error)
		configure func(*mockRepository)
		code      codes.Code
		want      proto.Message
	}{
		{"create/success", create(createReq), nil, codes.OK, &pb.CreateReportResponse{ReportId: want.ReportId, Status: protoOpen, CreatedAt: want.CreatedAt}},
		{"create/invalid request", create(&pb.CreateReportRequest{}), nil, codes.InvalidArgument, nil},
		{"create/self report", create(&pb.CreateReportRequest{ReporterUserId: want.ReporterUserId, TargetUserId: want.ReporterUserId, ReasonCode: "spam"}), nil, codes.InvalidArgument, nil},
		{"create/database failure", create(createReq), func(m *mockRepository) { m.createErr = failure }, codes.Internal, nil},
		{"get/success", get, nil, codes.OK, &pb.GetReportResponse{Report: want}},
		{"get/invalid request", func(h *Handler) (proto.Message, error) { return h.GetReport(ctx, &pb.GetReportRequest{}) }, nil, codes.InvalidArgument, nil},
		{"get/missing", get, func(m *mockRepository) { m.getErr = domain.ErrReportNotFound }, codes.NotFound, nil},
		{"get/database failure", get, func(m *mockRepository) { m.getErr = failure }, codes.Internal, nil},
		{"update/success", update, nil, codes.OK, &pb.UpdateReportResponse{Report: wantUpdated}},
		{"update/invalid request", func(h *Handler) (proto.Message, error) {
			return h.UpdateReport(ctx, &pb.UpdateReportRequest{ReportId: want.ReportId})
		}, nil, codes.InvalidArgument, nil},
		{"update/missing", update, func(m *mockRepository) { m.getErr = domain.ErrReportNotFound }, codes.NotFound, nil},
		{"update/forbidden transition", update, func(m *mockRepository) { m.report.Status = domain.ReportStatusResolved }, codes.FailedPrecondition, nil},
		{"update/conflict", update, func(m *mockRepository) { m.updateErr = domain.ErrReportConflict }, codes.Aborted, nil},
		{"update/database failure", update, func(m *mockRepository) { m.updateErr = failure }, codes.Internal, nil},
		{"list/success", list, nil, codes.OK, &pb.ListReportsResponse{Items: []*pb.Report{want}}},
		{"list/invalid request", func(h *Handler) (proto.Message, error) { return h.ListReports(ctx, &pb.ListReportsRequest{Status: 99}) }, nil, codes.InvalidArgument, nil},
		{"list/invalid cursor", func(h *Handler) (proto.Message, error) {
			return h.ListReports(ctx, &pb.ListReportsRequest{Cursor: "!"})
		}, nil, codes.InvalidArgument, nil},
		{"list/database failure", list, func(m *mockRepository) { m.listErr = failure }, codes.Internal, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &mockRepository{report: *report}
			if tc.configure != nil {
				tc.configure(repo)
			}
			got, err := tc.call(New(service.New(repo)))
			if status.Code(err) != tc.code {
				t.Fatalf("RPC error = %v, want code %v", err, tc.code)
			}
			if tc.code == codes.OK && !proto.Equal(got, tc.want) {
				t.Errorf("RPC response = %v, want %v", got, tc.want)
			}
			if tc.code != codes.OK && got.ProtoReflect().IsValid() {
				t.Errorf("unexpected RPC response on error = %v", got)
			}
		})
	}
}
