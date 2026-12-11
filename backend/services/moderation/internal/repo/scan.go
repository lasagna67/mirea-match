package repo

import (
	"github.com/lasagna67/mirea-match/backend/services/moderation/internal/domain"
)

type scanner interface {
	Scan(dest ...any) error
}

func scanReport(row scanner) (*domain.Report, error) {
	report := &domain.Report{}

	var (
		reason string
		status string
	)

	err := row.Scan(
		&report.ID,
		&report.ReporterID,
		&report.ReportedID,
		&reason,
		&report.Description,
		&status,
		&report.CreatedAt,
		&report.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	report.ReasonCode = domain.ReportReason(reason)
	report.Status = domain.ReportStatus(status)

	return report, nil
}
