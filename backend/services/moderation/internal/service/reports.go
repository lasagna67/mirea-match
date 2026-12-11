package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/lasagna67/mirea-match/backend/services/moderation/internal/domain"
)

const (
	defaultLimit = 20
	maxLimit     = 100
)

func (s *Service) CreateReport(
	ctx context.Context,
	input CreateReportInput,
) (*domain.Report, error) {
	report := &domain.Report{
		ReporterID:  input.ReporterID,
		ReportedID:  input.ReportedID,
		ReasonCode:  input.ReasonCode,
		Description: input.Description,
		Status:      domain.ReportStatusOpen,
	}

	if err := report.Validate(); err != nil {
		return nil, err
	}

	created, err := s.repo.CreateReport(ctx, report)
	if err != nil {
		return nil, fmt.Errorf("create report: %w", err)
	}

	return created, nil
}

func (s *Service) GetReport(
	ctx context.Context,
	id uuid.UUID,
) (*domain.Report, error) {
	if id == uuid.Nil {
		return nil, domain.ErrInvalidReport
	}

	report, err := s.repo.GetReport(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get report: %w", err)
	}

	return report, nil
}

func (s *Service) UpdateReportStatus(
	ctx context.Context,
	input UpdateReportStatusInput,
) (*domain.Report, error) {
	if input.ReportID == uuid.Nil {
		return nil, domain.ErrInvalidReport
	}

	if !input.Status.IsValid() {
		return nil, domain.ErrInvalidStatus
	}

	report, err := s.repo.GetReport(ctx, input.ReportID)
	if err != nil {
		return nil, fmt.Errorf("get report: %w", err)
	}

	previousStatus := report.Status

	if err := report.ChangeStatus(input.Status); err != nil {
		return nil, err
	}

	if previousStatus == report.Status {
		return report, nil
	}

	updated, err := s.repo.UpdateReportStatus(
		ctx,
		report.ID,
		previousStatus,
		report.Status,
	)
	if err != nil {
		return nil, fmt.Errorf("update report status: %w", err)
	}

	return updated, nil
}

func (s *Service) ListReports(
	ctx context.Context,
	input ListReportsInput,
) (*ListReportsResult, error) {
	limit := input.Limit

	if limit == 0 {
		limit = defaultLimit
	}

	if limit < 1 || limit > maxLimit {
		return nil, domain.ErrInvalidLimit
	}

	if input.Status != nil && !input.Status.IsValid() {
		return nil, domain.ErrInvalidStatus
	}

	cursor, err := decodeCursor(input.Cursor)
	if err != nil {
		return nil, err
	}

	reports, err := s.repo.ListReports(
		ctx,
		ListReportsParams{
			Status: input.Status,
			Cursor: cursor,
			Limit:  limit + 1,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("list reports: %w", err)
	}

	result := &ListReportsResult{
		Items: reports,
	}

	if len(reports) > limit {
		result.Items = reports[:limit]

		lastReport := result.Items[len(result.Items)-1]

		nextCursor, err := encodeCursor(
			ReportCursor{
				CreatedAt: lastReport.CreatedAt,
				ID:        lastReport.ID,
			},
		)
		if err != nil {
			return nil, fmt.Errorf("encode cursor: %w", err)
		}

		result.NextCursor = &nextCursor
	}

	return result, nil
}
