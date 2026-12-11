package moderation

import (
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"time"
)

type CreateReportInput struct {
	TargetUserID string  `json:"targetUserId"`
	ReasonCode   string  `json:"reasonCode"`
	Description  *string `json:"description"`
}

type UpdateStatusInput struct {
	Status         string  `json:"status"`
	ResolutionNote *string `json:"resolutionNote"`
}

type ReportQuery struct {
	Status     string
	Pagination httpinput.Pagination
}

type ReportReceipt struct {
	ReportID  string    `json:"reportId"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
}

type AdminReport struct {
	ReportReceipt
	ReporterUserID string     `json:"reporterUserId"`
	TargetUserID   string     `json:"targetUserId"`
	ReasonCode     string     `json:"reasonCode"`
	Description    *string    `json:"description,omitempty"`
	ResolutionNote *string    `json:"resolutionNote,omitempty"`
	UpdatedAt      *time.Time `json:"updatedAt,omitempty"`
}

type ReportPage struct {
	Items      []AdminReport `json:"items"`
	NextCursor *string       `json:"nextCursor"`
}
