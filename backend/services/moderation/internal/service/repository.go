package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/lasagna67/mirea-match/backend/services/moderation/internal/domain"
)

type Repository interface {
	CreateReport(
		ctx context.Context,
		report *domain.Report,
	) (*domain.Report, error)

	GetReport(
		ctx context.Context,
		id uuid.UUID,
	) (*domain.Report, error)

	UpdateReportStatus(
		ctx context.Context,
		id uuid.UUID,
		previousStatus domain.ReportStatus,
		newStatus domain.ReportStatus,
	) (*domain.Report, error)

	ListReports(
		ctx context.Context,
		params ListReportsParams,
	) ([]*domain.Report, error)
}

type ListReportsParams struct {
	Status *domain.ReportStatus
	Cursor *ReportCursor
	Limit  int
}

type ReportCursor struct {
	CreatedAt time.Time `json:"createdAt"`
	ID        uuid.UUID `json:"id"`
}
