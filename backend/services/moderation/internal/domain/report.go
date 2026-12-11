package domain

import (
	"time"

	"github.com/google/uuid"
)

type Report struct {
	ID          uuid.UUID
	ReporterID  uuid.UUID
	ReportedID  uuid.UUID
	ReasonCode  ReportReason
	Description string
	Status      ReportStatus
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (r Report) Validate() error {
	if r.ReporterID == uuid.Nil ||
		r.ReportedID == uuid.Nil {
		return ErrInvalidReport
	}

	if r.ReporterID == r.ReportedID {
		return ErrSelfReport
	}

	if !r.ReasonCode.IsValid() {
		return ErrInvalidReason
	}

	if !r.Status.IsValid() {
		return ErrInvalidStatus
	}

	return nil
}

func (r *Report) ChangeStatus(next ReportStatus) error {
	if !next.IsValid() {
		return ErrInvalidStatus
	}

	if !r.Status.CanTransitionTo(next) {
		return ErrInvalidStatusTransition
	}

	r.Status = next

	return nil
}
