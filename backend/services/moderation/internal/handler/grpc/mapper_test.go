package grpc

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/lasagna67/mirea-match/backend/api/gen/moderation/v1"
	"github.com/lasagna67/mirea-match/backend/services/moderation/internal/domain"
	"github.com/lasagna67/mirea-match/backend/services/moderation/internal/service"
)

const (
	protoOpen        = pb.ReportStatus_REPORT_STATUS_OPEN
	protoReview      = pb.ReportStatus_REPORT_STATUS_IN_REVIEW
	protoResolved    = pb.ReportStatus_REPORT_STATUS_RESOLVED
	protoDismissed   = pb.ReportStatus_REPORT_STATUS_DISMISSED
	protoUnspecified = pb.ReportStatus_REPORT_STATUS_UNSPECIFIED
)

func TestStatusMappers(t *testing.T) {
	for _, tc := range []struct {
		domain domain.ReportStatus
		proto  pb.ReportStatus
	}{
		{domain.ReportStatusOpen, protoOpen},
		{domain.ReportStatusInReview, protoReview},
		{domain.ReportStatusResolved, protoResolved},
		{domain.ReportStatusDismissed, protoDismissed},
	} {
		t.Run(string(tc.domain), func(t *testing.T) {
			if got, err := toDomainStatus(tc.proto); err != nil || got != tc.domain {
				t.Errorf("toDomainStatus() = %q, %v; want %q", got, err, tc.domain)
			}
			if got := toProtoStatus(tc.domain); got != tc.proto {
				t.Errorf("toProtoStatus() = %v, want %v", got, tc.proto)
			}
		})
	}
	for _, value := range []pb.ReportStatus{protoUnspecified, 99} {
		t.Run(value.String(), func(t *testing.T) {
			if got, err := toDomainStatus(value); got != "" || !errors.Is(err, domain.ErrInvalidStatus) {
				t.Errorf("toDomainStatus(%v) = %q, %v", value, got, err)
			}
		})
	}
	for _, value := range []domain.ReportStatus{"", "unknown"} {
		if got := toProtoStatus(value); got != protoUnspecified {
			t.Errorf("toProtoStatus(%q) = %v, want unspecified", value, got)
		}
	}
}

func TestRequestMappers(t *testing.T) {
	id, target := uuid.New(), uuid.New()
	t.Run("create", func(t *testing.T) {
		got, err := toCreateReportInput(&pb.CreateReportRequest{
			ReporterUserId: id.String(), TargetUserId: target.String(), ReasonCode: "spam", Description: "details",
		})
		want := service.CreateReportInput{ReporterID: id, ReportedID: target, ReasonCode: domain.ReportReasonSpam, Description: "details"}
		if err != nil || got != want {
			t.Errorf("create input = %+v, %v; want %+v", got, err, want)
		}
	})
	t.Run("get", func(t *testing.T) {
		if got, err := toGetReportID(&pb.GetReportRequest{ReportId: id.String()}); got != id || err != nil {
			t.Errorf("get ID = %v, %v; want %v", got, err, id)
		}
	})
	t.Run("invalid IDs", func(t *testing.T) {
		for _, invalid := range []string{"", "invalid", uuid.Nil.String()} {
			t.Run(invalid, func(t *testing.T) {
				_, reporterErr := toCreateReportInput(&pb.CreateReportRequest{ReporterUserId: invalid, TargetUserId: target.String()})
				_, targetErr := toCreateReportInput(&pb.CreateReportRequest{ReporterUserId: id.String(), TargetUserId: invalid})
				_, getErr := toGetReportID(&pb.GetReportRequest{ReportId: invalid})
				_, updateErr := toUpdateReportStatusInput(&pb.UpdateReportRequest{ReportId: invalid, Status: protoOpen})
				for name, err := range map[string]error{"reporter": reporterErr, "target": targetErr, "get": getErr, "update": updateErr} {
					if !errors.Is(err, domain.ErrInvalidReport) {
						t.Errorf("%s error = %v, want ErrInvalidReport", name, err)
					}
				}
			})
		}
	})
	t.Run("update", func(t *testing.T) {
		got, err := toUpdateReportStatusInput(&pb.UpdateReportRequest{ReportId: id.String(), Status: protoReview})
		want := service.UpdateReportStatusInput{ReportID: id, Status: domain.ReportStatusInReview}
		if err != nil || got != want {
			t.Errorf("update input = %+v, %v; want %+v", got, err, want)
		}
		for _, value := range []pb.ReportStatus{protoUnspecified, 99} {
			if _, err := toUpdateReportStatusInput(&pb.UpdateReportRequest{ReportId: id.String(), Status: value}); !errors.Is(err, domain.ErrInvalidStatus) {
				t.Errorf("update status %v error = %v, want ErrInvalidStatus", value, err)
			}
		}
	})
	t.Run("list", func(t *testing.T) {
		got, err := toListReportsInput(&pb.ListReportsRequest{Status: protoResolved, Cursor: "cursor", Limit: 5})
		if err != nil || got.Status == nil || *got.Status != domain.ReportStatusResolved || got.Cursor != "cursor" || got.Limit != 5 {
			t.Errorf("filtered list input = %+v, %v", got, err)
		}
		if got, err := toListReportsInput(&pb.ListReportsRequest{}); err != nil || got != (service.ListReportsInput{}) {
			t.Errorf("unfiltered list input = %+v, %v", got, err)
		}
		if _, err := toListReportsInput(&pb.ListReportsRequest{Status: 99}); !errors.Is(err, domain.ErrInvalidStatus) {
			t.Errorf("unknown list status error = %v, want ErrInvalidStatus", err)
		}
	})
}

func reportFixture() (*domain.Report, *pb.Report) {
	report := &domain.Report{
		ID: uuid.New(), ReporterID: uuid.New(), ReportedID: uuid.New(), ReasonCode: domain.ReportReasonSpam,
		Description: "details", Status: domain.ReportStatusOpen, CreatedAt: time.Unix(1, 123456789).UTC(), UpdatedAt: time.Unix(2, 987654321).UTC(),
	}
	want := &pb.Report{
		ReportId: report.ID.String(), ReporterUserId: report.ReporterID.String(), TargetUserId: report.ReportedID.String(),
		ReasonCode: "spam", Description: "details", Status: protoOpen,
		CreatedAt: &timestamppb.Timestamp{Seconds: 1, Nanos: 123456789},
		UpdatedAt: &timestamppb.Timestamp{Seconds: 2, Nanos: 987654321},
	}
	return report, want
}

func TestResponseMappers(t *testing.T) {
	report, want := reportFixture()
	second, wantSecond := reportFixture()
	cursor := ""
	for _, tc := range []struct {
		name      string
		got, want proto.Message
	}{
		{"report", toProtoReport(report), want},
		{"create", toCreateReportResponse(report), &pb.CreateReportResponse{ReportId: want.ReportId, Status: want.Status, CreatedAt: want.CreatedAt}},
		{"get", toGetReportResponse(report), &pb.GetReportResponse{Report: want}},
		{"update", toUpdateReportResponse(report), &pb.UpdateReportResponse{Report: want}},
		{"list with optional cursor", toListReportsResponse(&service.ListReportsResult{Items: []*domain.Report{report, second}, NextCursor: &cursor}), &pb.ListReportsResponse{Items: []*pb.Report{want, wantSecond}, NextCursor: &cursor}},
		{"empty list", toListReportsResponse(&service.ListReportsResult{}), &pb.ListReportsResponse{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if !proto.Equal(tc.got, tc.want) {
				t.Errorf("response = %v, want %v", tc.got, tc.want)
			}
		})
	}
	if got := toProtoReport(nil); got != nil {
		t.Errorf("toProtoReport(nil) = %v", got)
	}
}
