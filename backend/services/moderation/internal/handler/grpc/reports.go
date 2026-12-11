package grpc

import (
	"context"

	moderationv1 "github.com/lasagna67/mirea-match/backend/api/gen/moderation/v1"
)

func (h *Handler) CreateReport(
	ctx context.Context,
	req *moderationv1.CreateReportRequest,
) (*moderationv1.CreateReportResponse, error) {
	input, err := toCreateReportInput(req)
	if err != nil {
		return nil, toGRPCError(err)
	}

	report, err := h.service.CreateReport(ctx, input)
	if err != nil {
		return nil, toGRPCError(err)
	}

	return toCreateReportResponse(report), nil
}

func (h *Handler) GetReport(
	ctx context.Context,
	req *moderationv1.GetReportRequest,
) (*moderationv1.GetReportResponse, error) {
	id, err := toGetReportID(req)
	if err != nil {
		return nil, toGRPCError(err)
	}

	report, err := h.service.GetReport(ctx, id)
	if err != nil {
		return nil, toGRPCError(err)
	}

	return toGetReportResponse(report), nil
}

func (h *Handler) UpdateReport(
	ctx context.Context,
	req *moderationv1.UpdateReportRequest,
) (*moderationv1.UpdateReportResponse, error) {
	input, err := toUpdateReportStatusInput(req)
	if err != nil {
		return nil, toGRPCError(err)
	}

	report, err := h.service.UpdateReportStatus(ctx, input)
	if err != nil {
		return nil, toGRPCError(err)
	}

	return toUpdateReportResponse(report), nil
}

func (h *Handler) ListReports(
	ctx context.Context,
	req *moderationv1.ListReportsRequest,
) (*moderationv1.ListReportsResponse, error) {
	input, err := toListReportsInput(req)
	if err != nil {
		return nil, toGRPCError(err)
	}

	result, err := h.service.ListReports(ctx, input)
	if err != nil {
		return nil, toGRPCError(err)
	}

	return toListReportsResponse(result), nil
}
