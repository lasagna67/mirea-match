package repo

import (
	_ "embed"

	"github.com/lasagna67/mirea-match/backend/services/moderation/pkg/postgres"
)

type PostgresRepository struct {
	db *postgres.Postgres
}

func NewPostgresRepository(db *postgres.Postgres) *PostgresRepository {
	return &PostgresRepository{db: db}
}

//go:embed query/create_report.sql
var CreateReportQuery string

//go:embed query/get_report.sql
var GetReportQuery string

//go:embed query/report_list.sql
var ReportListQuery string

//go:embed query/update_report_status.sql
var UpdateReportStatusQuery string
