package repo

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/lasagna67/mirea-match/backend/services/moderation/internal/domain"
	"github.com/lasagna67/mirea-match/backend/services/moderation/internal/service"
)

var _ service.Repository = (*PostgresRepository)(nil)

func (p *PostgresRepository) CreateReport(
	ctx context.Context,
	report *domain.Report,
) (*domain.Report, error) {
	if report == nil {
		return nil, domain.ErrInvalidReport
	}

	created, err := scanReport(
		p.db.Pool().QueryRow(
			ctx,
			CreateReportQuery,
			report.ReporterID,
			report.ReportedID,
			string(report.ReasonCode),
			report.Description,
			string(report.Status),
		),
	)
	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) {
			if pgErr.Code == "23514" &&
				pgErr.ConstraintName == "reports_no_self_report" {
				return nil, domain.ErrSelfReport
			}
		}

		return nil, fmt.Errorf("create report: %w", err)
	}

	return created, nil
}

func (p *PostgresRepository) GetReport(
	ctx context.Context,
	id uuid.UUID,
) (*domain.Report, error) {
	report, err := scanReport(
		p.db.Pool().QueryRow(
			ctx,
			GetReportQuery,
			id,
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrReportNotFound
		}

		return nil, fmt.Errorf("get report: %w", err)
	}

	return report, nil
}

func (p *PostgresRepository) UpdateReportStatus(
	ctx context.Context,
	id uuid.UUID,
	previousStatus domain.ReportStatus,
	newStatus domain.ReportStatus,
) (*domain.Report, error) {
	report, err := scanReport(
		p.db.Pool().QueryRow(
			ctx,
			UpdateReportStatusQuery,
			string(newStatus),
			id,
			string(previousStatus),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			_, getErr := p.GetReport(ctx, id)
			if getErr != nil {
				return nil, fmt.Errorf(
					"check report after update: %w",
					getErr,
				)
			}

			return nil, domain.ErrReportConflict
		}

		return nil, fmt.Errorf("update report status: %w", err)
	}

	return report, nil
}

func (p *PostgresRepository) ListReports(
	ctx context.Context,
	params service.ListReportsParams,
) ([]*domain.Report, error) {
	var (
		status          any
		cursorCreatedAt any
		cursorID        any
	)

	if params.Status != nil {
		status = string(*params.Status)
	}

	if params.Cursor != nil {
		cursorCreatedAt = params.Cursor.CreatedAt
		cursorID = params.Cursor.ID
	}

	rows, err := p.db.Pool().Query(
		ctx,
		ReportListQuery,
		status,
		cursorCreatedAt,
		cursorID,
		params.Limit,
	)
	if err != nil {
		return nil, fmt.Errorf("list reports: %w", err)
	}
	defer rows.Close()

	reports := make([]*domain.Report, 0)

	for rows.Next() {
		report, err := scanReport(rows)
		if err != nil {
			return nil, fmt.Errorf("scan report: %w", err)
		}

		reports = append(reports, report)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate reports: %w", err)
	}

	return reports, nil
}
