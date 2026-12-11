package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestReportValidate(t *testing.T) {
	report := Report{
		ID: uuid.New(), ReporterID: uuid.New(), ReportedID: uuid.New(), ReasonCode: ReportReasonSpam,
		Description: "details", Status: ReportStatusOpen, CreatedAt: time.Unix(1, 0), UpdatedAt: time.Unix(2, 0),
	}
	for _, tc := range []struct {
		name   string
		change func(*Report)
		want   error
	}{
		{"valid", func(*Report) {}, nil},
		{"missing reporter", func(r *Report) { r.ReporterID = uuid.Nil }, ErrInvalidReport},
		{"missing target", func(r *Report) { r.ReportedID = uuid.Nil }, ErrInvalidReport},
		{"self report", func(r *Report) { r.ReportedID = r.ReporterID }, ErrSelfReport},
		{"unknown reason", func(r *Report) { r.ReasonCode = "unknown" }, ErrInvalidReason},
		{"unknown status", func(r *Report) { r.Status = "unknown" }, ErrInvalidStatus},
		{"optional description", func(r *Report) { r.Description = "" }, nil},
		{"unsaved", func(r *Report) { r.ID, r.CreatedAt, r.UpdatedAt = uuid.Nil, time.Time{}, time.Time{} }, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := report
			tc.change(&input)
			if err := input.Validate(); !errors.Is(err, tc.want) {
				t.Errorf("Validate() = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestReportChangeStatus(t *testing.T) {
	for _, tc := range []struct {
		name     string
		from, to ReportStatus
		want     error
	}{
		{"allowed", ReportStatusOpen, ReportStatusInReview, nil},
		{"forbidden", ReportStatusResolved, ReportStatusInReview, ErrInvalidStatusTransition},
		{"unknown", ReportStatusOpen, "unknown", ErrInvalidStatus},
		{"same", ReportStatusDismissed, ReportStatusDismissed, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			report := Report{ID: uuid.New(), Status: tc.from, UpdatedAt: time.Unix(2, 0)}
			expected := report
			if tc.want == nil {
				expected.Status = tc.to
			}
			if err := report.ChangeStatus(tc.to); !errors.Is(err, tc.want) {
				t.Fatalf("ChangeStatus() = %v, want %v", err, tc.want)
			}
			if report != expected {
				t.Errorf("report = %+v, want %+v", report, expected)
			}
		})
	}
}
