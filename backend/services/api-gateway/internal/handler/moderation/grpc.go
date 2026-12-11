package moderation

import (
	"context"
	"strings"
	"time"

	moderationv1 "github.com/lasagna67/mirea-match/backend/api/gen/moderation/v1"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const moderationRPCTimeout = 3 * time.Second

type grpcModeration struct {
	client moderationv1.ModerationServiceClient
}

func NewGRPCHandler(client moderationv1.ModerationServiceClient) Handler {
	return Handler{Backend: grpcModeration{client: client}}
}

func (b grpcModeration) CreateReport(ctx context.Context, reporterID string, input CreateReportInput) (ReportReceipt, error) {
	ctx, cancel := context.WithTimeout(ctx, moderationRPCTimeout)
	defer cancel()
	request := &moderationv1.CreateReportRequest{
		ReporterUserId: reporterID, TargetUserId: input.TargetUserID, ReasonCode: input.ReasonCode,
	}
	if input.Description != nil {
		request.Description = *input.Description
	}
	response, err := b.client.CreateReport(ctx, request)
	if err != nil {
		return ReportReceipt{}, createReportRPCError(err)
	}
	return fromGRPCReceipt(response.GetReportId(), response.GetStatus(), response.GetCreatedAt())
}

// CreateReport returns plain InvalidArgument for these two domain rules.
// Add field details so the common HTTP mapper can distinguish them from malformed requests.
func createReportRPCError(err error) error {
	st := status.Convert(err)
	if st.Code() != codes.InvalidArgument {
		return err
	}
	var field string
	switch st.Message() {
	case "invalid report reason":
		field = "reasonCode"
	case "cannot report yourself":
		field = "targetUserId"
	default:
		return err
	}
	for _, detail := range st.Details() {
		if _, ok := detail.(*errdetails.BadRequest); ok {
			return err
		}
	}
	detailed, detailErr := st.WithDetails(&errdetails.BadRequest{
		FieldViolations: []*errdetails.BadRequest_FieldViolation{{Field: field, Description: st.Message()}},
	})
	if detailErr != nil {
		return err
	}
	return detailed.Err()
}

func (b grpcModeration) ListReports(ctx context.Context, _ string, query ReportQuery) (ReportPage, error) {
	ctx, cancel := context.WithTimeout(ctx, moderationRPCTimeout)
	defer cancel()
	response, err := b.client.ListReports(ctx, &moderationv1.ListReportsRequest{
		Status: toGRPCReportStatus(query.Status), Cursor: query.Pagination.Cursor, Limit: int32(query.Pagination.Limit),
	})
	if err != nil {
		return ReportPage{}, err
	}
	if response == nil {
		return ReportPage{}, status.Error(codes.Internal, "Moderation returned no report page")
	}
	items := make([]AdminReport, 0, len(response.GetItems()))
	for _, report := range response.GetItems() {
		item, err := fromGRPCReport(report)
		if err != nil {
			return ReportPage{}, err
		}
		items = append(items, item)
	}
	return ReportPage{Items: items, NextCursor: response.NextCursor}, nil
}

func (b grpcModeration) GetReport(ctx context.Context, _ string, reportID string) (AdminReport, error) {
	ctx, cancel := context.WithTimeout(ctx, moderationRPCTimeout)
	defer cancel()
	response, err := b.client.GetReport(ctx, &moderationv1.GetReportRequest{ReportId: reportID})
	if err != nil {
		return AdminReport{}, err
	}
	return fromGRPCReport(response.GetReport())
}

func (b grpcModeration) UpdateReportStatus(ctx context.Context, _ string, reportID string, input UpdateStatusInput) (AdminReport, error) {
	if input.ResolutionNote != nil {
		// The current RPC only persists status. Reject the note before changing the report.
		invalid, err := status.New(codes.InvalidArgument, "Moderation does not support resolution notes").WithDetails(&errdetails.BadRequest{
			FieldViolations: []*errdetails.BadRequest_FieldViolation{{Field: "resolutionNote"}},
		})
		if err != nil {
			return AdminReport{}, err
		}
		return AdminReport{}, invalid.Err()
	}
	ctx, cancel := context.WithTimeout(ctx, moderationRPCTimeout)
	defer cancel()
	response, err := b.client.UpdateReport(ctx, &moderationv1.UpdateReportRequest{
		ReportId: reportID, Status: toGRPCReportStatus(input.Status),
	})
	if err != nil {
		return AdminReport{}, err
	}
	return fromGRPCReport(response.GetReport())
}

func toGRPCReportStatus(value string) moderationv1.ReportStatus {
	return moderationv1.ReportStatus(moderationv1.ReportStatus_value["REPORT_STATUS_"+value])
}

func fromGRPCReceipt(reportID string, state moderationv1.ReportStatus, createdAt *timestamppb.Timestamp) (ReportReceipt, error) {
	if err := createdAt.CheckValid(); err != nil {
		return ReportReceipt{}, status.Error(codes.Internal, "Moderation returned an invalid creation timestamp")
	}
	return ReportReceipt{
		ReportID: reportID, Status: strings.TrimPrefix(state.String(), "REPORT_STATUS_"), CreatedAt: createdAt.AsTime(),
	}, nil
}

func fromGRPCReport(report *moderationv1.Report) (AdminReport, error) {
	receipt, err := fromGRPCReceipt(report.GetReportId(), report.GetStatus(), report.GetCreatedAt())
	if err != nil {
		return AdminReport{}, err
	}
	result := AdminReport{
		ReportReceipt: receipt, ReporterUserID: report.GetReporterUserId(),
		TargetUserID: report.GetTargetUserId(), ReasonCode: report.GetReasonCode(),
	}
	if report.GetDescription() != "" {
		result.Description = &report.Description
	}
	if updatedAt := report.GetUpdatedAt(); updatedAt != nil {
		if err := updatedAt.CheckValid(); err != nil {
			return AdminReport{}, status.Error(codes.Internal, "Moderation returned an invalid update timestamp")
		}
		at := updatedAt.AsTime()
		result.UpdatedAt = &at
	}
	return result, nil
}
