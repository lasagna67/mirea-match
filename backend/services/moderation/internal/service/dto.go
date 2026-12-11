package service

import (
	"github.com/google/uuid"

	"github.com/lasagna67/mirea-match/backend/services/moderation/internal/domain"
)

type CreateReportInput struct {
	ReporterID  uuid.UUID
	ReportedID  uuid.UUID
	ReasonCode  domain.ReportReason
	Description string
}

type UpdateReportStatusInput struct {
	ReportID uuid.UUID
	Status   domain.ReportStatus
}

type ListReportsInput struct {
	Status *domain.ReportStatus
	Cursor string
	Limit  int
}

type ListReportsResult struct {
	Items      []*domain.Report
	NextCursor *string
}
