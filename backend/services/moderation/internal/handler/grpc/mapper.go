package grpc

import (
	"fmt"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	moderationv1 "github.com/lasagna67/mirea-match/backend/api/gen/moderation/v1"
	"github.com/lasagna67/mirea-match/backend/services/moderation/internal/domain"
	"github.com/lasagna67/mirea-match/backend/services/moderation/internal/service"
)

// Request mappers.

func toCreateReportInput(
	req *moderationv1.CreateReportRequest,
) (service.CreateReportInput, error) {
	reporterID, err := parseUUID(req.GetReporterUserId())
	if err != nil {
		return service.CreateReportInput{},
			fmt.Errorf("reporter_user_id: %w", err)
	}

	reportedID, err := parseUUID(req.GetTargetUserId())
	if err != nil {
		return service.CreateReportInput{},
			fmt.Errorf("target_user_id: %w", err)
	}

	return service.CreateReportInput{
		ReporterID:  reporterID,
		ReportedID:  reportedID,
		ReasonCode:  domain.ReportReason(req.GetReasonCode()),
		Description: req.GetDescription(),
	}, nil
}

func toGetReportID(
	req *moderationv1.GetReportRequest,
) (uuid.UUID, error) {
	return parseUUID(req.GetReportId())
}

func toUpdateReportStatusInput(
	req *moderationv1.UpdateReportRequest,
) (service.UpdateReportStatusInput, error) {
	reportID, err := parseUUID(req.GetReportId())
	if err != nil {
		return service.UpdateReportStatusInput{}, err
	}

	reportStatus, err := toDomainStatus(req.GetStatus())
	if err != nil {
		return service.UpdateReportStatusInput{}, err
	}

	return service.UpdateReportStatusInput{
		ReportID: reportID,
		Status:   reportStatus,
	}, nil
}

func toListReportsInput(
	req *moderationv1.ListReportsRequest,
) (service.ListReportsInput, error) {
	var reportStatus *domain.ReportStatus

	if req.GetStatus() != moderationv1.
		ReportStatus_REPORT_STATUS_UNSPECIFIED {

		value, err := toDomainStatus(req.GetStatus())
		if err != nil {
			return service.ListReportsInput{}, err
		}

		reportStatus = &value
	}

	return service.ListReportsInput{
		Status: reportStatus,
		Cursor: req.GetCursor(),
		Limit:  int(req.GetLimit()),
	}, nil
}

// Response mappers.

func toProtoReport(
	report *domain.Report,
) *moderationv1.Report {
	if report == nil {
		return nil
	}

	return &moderationv1.Report{
		ReportId:       report.ID.String(),
		ReporterUserId: report.ReporterID.String(),
		TargetUserId:   report.ReportedID.String(),
		ReasonCode:     string(report.ReasonCode),
		Description:    report.Description,
		Status:         toProtoStatus(report.Status),
		CreatedAt:      timestamppb.New(report.CreatedAt),
		UpdatedAt:      timestamppb.New(report.UpdatedAt),
	}
}

func toCreateReportResponse(
	report *domain.Report,
) *moderationv1.CreateReportResponse {
	return &moderationv1.CreateReportResponse{
		ReportId:  report.ID.String(),
		Status:    toProtoStatus(report.Status),
		CreatedAt: timestamppb.New(report.CreatedAt),
	}
}

func toGetReportResponse(
	report *domain.Report,
) *moderationv1.GetReportResponse {
	return &moderationv1.GetReportResponse{
		Report: toProtoReport(report),
	}
}

func toUpdateReportResponse(
	report *domain.Report,
) *moderationv1.UpdateReportResponse {
	return &moderationv1.UpdateReportResponse{
		Report: toProtoReport(report),
	}
}

func toListReportsResponse(
	result *service.ListReportsResult,
) *moderationv1.ListReportsResponse {
	items := make(
		[]*moderationv1.Report,
		0,
		len(result.Items),
	)

	for _, report := range result.Items {
		items = append(items, toProtoReport(report))
	}

	return &moderationv1.ListReportsResponse{
		Items:      items,
		NextCursor: result.NextCursor,
	}
}

// Status mappers.

func toDomainStatus(
	value moderationv1.ReportStatus,
) (domain.ReportStatus, error) {
	switch value {
	case moderationv1.ReportStatus_REPORT_STATUS_OPEN:
		return domain.ReportStatusOpen, nil

	case moderationv1.ReportStatus_REPORT_STATUS_IN_REVIEW:
		return domain.ReportStatusInReview, nil

	case moderationv1.ReportStatus_REPORT_STATUS_RESOLVED:
		return domain.ReportStatusResolved, nil

	case moderationv1.ReportStatus_REPORT_STATUS_DISMISSED:
		return domain.ReportStatusDismissed, nil

	default:
		return "", domain.ErrInvalidStatus
	}
}

func toProtoStatus(
	value domain.ReportStatus,
) moderationv1.ReportStatus {
	switch value {
	case domain.ReportStatusOpen:
		return moderationv1.ReportStatus_REPORT_STATUS_OPEN

	case domain.ReportStatusInReview:
		return moderationv1.ReportStatus_REPORT_STATUS_IN_REVIEW

	case domain.ReportStatusResolved:
		return moderationv1.ReportStatus_REPORT_STATUS_RESOLVED

	case domain.ReportStatusDismissed:
		return moderationv1.ReportStatus_REPORT_STATUS_DISMISSED

	default:
		return moderationv1.ReportStatus_REPORT_STATUS_UNSPECIFIED
	}
}

// Helpers.

func parseUUID(value string) (uuid.UUID, error) {
	id, err := uuid.Parse(value)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, domain.ErrInvalidReport
	}

	return id, nil
}
