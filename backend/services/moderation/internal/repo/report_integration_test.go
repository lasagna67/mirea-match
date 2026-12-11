//go:build integration

package repo_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/lasagna67/mirea-match/backend/services/moderation/internal/domain"
	"github.com/lasagna67/mirea-match/backend/services/moderation/internal/service"
)

const (
	open      = domain.ReportStatusOpen
	review    = domain.ReportStatusInReview
	resolved  = domain.ReportStatusResolved
	dismissed = domain.ReportStatusDismissed
)

func TestMigrations(t *testing.T) {
	db := openTestDatabase(t)
	ctx := t.Context()
	objects := func(want bool) {
		t.Helper()
		var table, primaryKey, noSelfReport, orderIndex, statusIndex, reason, status bool
		err := db.Pool().QueryRow(ctx, `
			SELECT to_regclass('reports') IS NOT NULL,
				EXISTS (SELECT FROM pg_constraint WHERE conrelid = to_regclass('reports') AND conname = 'reports_pkey' AND contype = 'p'),
				EXISTS (SELECT FROM pg_constraint WHERE conrelid = to_regclass('reports') AND conname = 'reports_no_self_report' AND contype = 'c'),
				to_regclass('idx_reports_created_at_id') IS NOT NULL,
				to_regclass('idx_reports_status_created_at_id') IS NOT NULL,
				to_regtype('report_reason') IS NOT NULL,
				to_regtype('report_status') IS NOT NULL
		`).Scan(&table, &primaryKey, &noSelfReport, &orderIndex, &statusIndex, &reason, &status)
		if err != nil {
			t.Fatal(err)
		}
		for name, exists := range map[string]bool{
			"reports": table, "reports_pkey": primaryKey, "reports_no_self_report": noSelfReport,
			"idx_reports_created_at_id": orderIndex, "idx_reports_status_created_at_id": statusIndex,
			"report_reason": reason, "report_status": status,
		} {
			if exists != want {
				t.Errorf("%s exists = %t, want %t", name, exists, want)
			}
		}
	}
	for _, step := range []string{"up", "down", "up again"} {
		t.Run(step, func(t *testing.T) {
			if step == "down" {
				if _, err := db.migrations.Down(ctx); err != nil {
					t.Fatal(err)
				}
			} else {
				if applied, err := db.migrations.Up(ctx); err != nil || len(applied) == 0 {
					t.Fatalf("goose up applied %d migrations: %v", len(applied), err)
				}
			}
			objects(step != "down")
		})
		if t.Failed() {
			return
		}
	}
}

func newReport() domain.Report {
	return domain.Report{
		ReporterID: uuid.New(), ReportedID: uuid.New(), ReasonCode: domain.ReportReasonSpam,
		Description: "details", Status: open,
	}
}

func createReport(t *testing.T, db *testDatabase, input domain.Report) *domain.Report {
	t.Helper()
	got, err := db.CreateReport(t.Context(), &input)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID == uuid.Nil || got.CreatedAt.IsZero() || !got.UpdatedAt.Equal(got.CreatedAt) {
		t.Fatalf("invalid generated fields: %+v", got)
	}
	input.ID, input.CreatedAt, input.UpdatedAt = got.ID, got.CreatedAt, got.UpdatedAt
	if *got != input {
		t.Errorf("created = %+v, want %+v", *got, input)
	}
	return got
}

func testRepositoryCreateReport(t *testing.T, db *testDatabase) {
	reasons := []domain.ReportReason{
		domain.ReportReasonSpam, domain.ReportReasonInsult, domain.ReportReasonFakeProfile,
		domain.ReportReasonInappropriateContent, domain.ReportReasonOther,
	}
	statuses := []domain.ReportStatus{open, review, resolved, dismissed}
	for _, tc := range []struct {
		query string
		want  []string
	}{
		{"SELECT enum_range(NULL::report_reason)::text[]", enumStrings(reasons)},
		{"SELECT enum_range(NULL::report_status)::text[]", enumStrings(statuses)},
	} {
		var got []string
		if err := db.Pool().QueryRow(t.Context(), tc.query).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("enum labels = %v, want %v", got, tc.want)
		}
	}
	seen := make(map[uuid.UUID]bool)
	for _, reason := range reasons {
		t.Run(string(reason), func(t *testing.T) {
			input := newReport()
			input.ReasonCode = reason
			created := createReport(t, db, input)
			if seen[created.ID] {
				t.Errorf("duplicate generated UUID %v", created.ID)
			}
			seen[created.ID] = true
			assertStoredReport(t, db, created)
		})
	}
	if got, err := db.CreateReport(t.Context(), nil); got != nil || !errors.Is(err, domain.ErrInvalidReport) {
		t.Errorf("CreateReport(nil) = %+v, %v", got, err)
	}
}

func enumStrings[T ~string](labels []T) []string {
	values := make([]string, len(labels))
	for i, label := range labels {
		values[i] = string(label)
	}
	return values
}

func assertStoredReport(t *testing.T, db *testDatabase, want *domain.Report) {
	t.Helper()
	got, err := db.GetReport(t.Context(), want.ID)
	if err != nil || got == nil || *got != *want {
		t.Errorf("GetReport(%v) = %+v, %v; want %+v", want.ID, got, err, want)
	}
}

func testRepositoryGetReport(t *testing.T, db *testDatabase) {
	want := createReport(t, db, newReport())
	t.Run("existing", func(t *testing.T) { assertStoredReport(t, db, want) })
	t.Run("missing", func(t *testing.T) {
		if got, err := db.GetReport(t.Context(), uuid.New()); got != nil || !errors.Is(err, domain.ErrReportNotFound) {
			t.Errorf("GetReport(missing) = %+v, %v", got, err)
		}
	})
}

func testRepositoryConstraints(t *testing.T, db *testDatabase) {
	input := newReport()
	input.ReportedID = input.ReporterID
	if _, err := db.CreateReport(t.Context(), &input); !errors.Is(err, domain.ErrSelfReport) {
		t.Errorf("self report error = %v, want ErrSelfReport", err)
	}

	values := []any{uuid.New(), uuid.New(), uuid.New(), "spam", "", "open", time.Now(), time.Now()}
	const insert = `
		INSERT INTO reports (id, reporter_id, reported_user_id, reason, description, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	for i, column := range []string{"id", "reporter_id", "reported_user_id", "reason", "description", "status", "created_at", "updated_at"} {
		t.Run("null "+column, func(t *testing.T) {
			args := slices.Clone(values)
			args[i] = nil
			_, err := db.Pool().Exec(t.Context(), insert, args...)
			assertPGError(t, err, "23502", column)
		})
	}
	for _, tc := range []struct {
		name  string
		index int
	}{{"unknown reason", 3}, {"unknown status", 5}} {
		t.Run(tc.name, func(t *testing.T) {
			args := slices.Clone(values)
			args[tc.index] = "unknown"
			_, err := db.Pool().Exec(t.Context(), insert, args...)
			assertPGError(t, err, "22P02", "")
		})
	}
}

func assertPGError(t *testing.T, err error, code, column string) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != code || pgErr.ColumnName != column {
		t.Errorf("PostgreSQL error = %+v, want SQLSTATE %s, column %q", pgErr, code, column)
	}
}

func testRepositoryUpdateReportStatus(t *testing.T, db *testDatabase) {
	ctx := t.Context()
	created := createReport(t, db, newReport())
	// Give the row a known earlier timestamp so the test needs no timing delay.
	previousTime := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	if _, err := db.Pool().Exec(ctx, "UPDATE reports SET updated_at = $1 WHERE id = $2", previousTime, created.ID); err != nil {
		t.Fatal(err)
	}
	updated, err := db.UpdateReportStatus(ctx, created.ID, open, review)
	if err != nil {
		t.Fatal(err)
	}
	if !updated.UpdatedAt.After(previousTime) {
		t.Errorf("updated_at = %v, want after %v", updated.UpdatedAt, previousTime)
	}
	want := *created
	want.Status, want.UpdatedAt = review, updated.UpdatedAt
	if *updated != want {
		t.Errorf("updated = %+v, want %+v", *updated, want)
	}
	t.Run("missing", func(t *testing.T) {
		if _, err := db.UpdateReportStatus(t.Context(), uuid.New(), open, review); !errors.Is(err, domain.ErrReportNotFound) {
			t.Errorf("update error = %v, want ErrReportNotFound", err)
		}
	})
	t.Run("conflict", func(t *testing.T) {
		if _, err := db.UpdateReportStatus(t.Context(), created.ID, open, dismissed); !errors.Is(err, domain.ErrReportConflict) {
			t.Errorf("update error = %v, want ErrReportConflict", err)
		}
		assertStoredReport(t, db, &want)
	})
}

func testRepositoryConcurrentUpdate(t *testing.T, db *testDatabase) {
	ctx := t.Context()
	created := createReport(t, db, newReport())
	type result struct {
		next   domain.ReportStatus
		report *domain.Report
		err    error
	}
	ready := make(chan struct{}, 2)
	start := make(chan struct{})
	results := make(chan result, 2)
	for _, next := range []domain.ReportStatus{resolved, dismissed} {
		go func() {
			ready <- struct{}{}
			<-start
			report, err := db.UpdateReportStatus(ctx, created.ID, open, next)
			results <- result{next, report, err}
		}()
	}
	<-ready
	<-ready
	close(start)

	var winner *domain.Report
	var wins, conflicts int
	for range 2 {
		res := <-results
		switch {
		case res.err == nil:
			wins++
			winner = res.report
			if winner == nil || winner.Status != res.next {
				t.Errorf("winning update returned %+v, want status %q", winner, res.next)
			}
		case errors.Is(res.err, domain.ErrReportConflict):
			conflicts++
			if res.report != nil {
				t.Errorf("conflicting update returned %+v", res.report)
			}
		default:
			t.Errorf("unexpected update error: %v", res.err)
		}
	}
	if wins != 1 || conflicts != 1 || winner == nil {
		t.Fatalf("got %d wins and %d conflicts, want one of each", wins, conflicts)
	}
	assertStoredReport(t, db, winner)
}

// The same timestamp spans several pages, while IDs deliberately differ from insertion order.
func seedReports(t *testing.T, db *testDatabase) []uuid.UUID {
	t.Helper()
	ids := []uuid.UUID{
		uuid.MustParse("00000000-0000-0000-0000-000000000001"),
		uuid.MustParse("00000000-0000-0000-0000-000000000002"),
		uuid.MustParse("00000000-0000-0000-0000-000000000003"),
		uuid.MustParse("00000000-0000-0000-0000-000000000004"),
		uuid.MustParse("00000000-0000-0000-0000-000000000005"),
		uuid.MustParse("00000000-0000-0000-0000-000000000006"),
	}
	at := time.Date(2026, 12, 9, 12, 48, 4, 123456000, time.UTC)
	for _, row := range []struct {
		index   int
		created time.Time
		status  domain.ReportStatus
	}{
		{3, at, open},
		{0, at.Add(time.Second), open},
		{2, at, review},
		{5, at.Add(-time.Second), open},
		{1, at, open},
		{4, at, open},
	} {
		input := newReport()
		_, err := db.Pool().Exec(t.Context(), `
			INSERT INTO reports (id, reporter_id, reported_user_id, reason, status, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $6)
		`, ids[row.index], input.ReporterID, input.ReportedID, string(input.ReasonCode), string(row.status), row.created)
		if err != nil {
			t.Fatal(err)
		}
	}
	return []uuid.UUID{ids[0], ids[4], ids[3], ids[2], ids[1], ids[5]}
}

func reportIDs(reports []*domain.Report) []uuid.UUID {
	ids := make([]uuid.UUID, len(reports))
	for i, report := range reports {
		ids[i] = report.ID
	}
	return ids
}

func testRepositoryListReports(t *testing.T, db *testDatabase) {
	t.Run("empty", func(t *testing.T) {
		got, err := db.ListReports(t.Context(), service.ListReportsParams{Limit: 10})
		if err != nil || len(got) != 0 {
			t.Errorf("ListReports(empty) = %v, %v", got, err)
		}
	})
	want := seedReports(t, db)
	filter := review
	for _, tc := range []struct {
		name   string
		params service.ListReportsParams
		want   []uuid.UUID
	}{
		{"all in descending order", service.ListReportsParams{Limit: 10}, want},
		{"filtered", service.ListReportsParams{Limit: 10, Status: &filter}, want[3:4]},
		{"limited", service.ListReportsParams{Limit: 2}, want[:2]},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reports, err := db.ListReports(t.Context(), tc.params)
			if got := reportIDs(reports); err != nil || !slices.Equal(got, tc.want) {
				t.Errorf("ListReports() IDs = %v, %v; want %v", got, err, tc.want)
			}
		})
	}
}

func testRepositoryPagination(t *testing.T, db *testDatabase) {
	all := seedReports(t, db)
	filter := open
	svc := service.New(db)
	for _, tc := range []struct {
		name   string
		status *domain.ReportStatus
		want   []uuid.UUID
	}{
		{"all", nil, all},
		{"filtered", &filter, []uuid.UUID{all[0], all[1], all[2], all[4], all[5]}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const limit = 2
			input := service.ListReportsInput{Status: tc.status, Limit: limit}
			for offset := 0; offset < len(tc.want); offset += limit {
				page, err := svc.ListReports(t.Context(), input)
				if err != nil {
					t.Fatal(err)
				}
				end := min(offset+limit, len(tc.want))
				if got := reportIDs(page.Items); !slices.Equal(got, tc.want[offset:end]) {
					t.Fatalf("page at offset %d = %v, want %v", offset, got, tc.want[offset:end])
				}
				if end == len(tc.want) {
					if page.NextCursor != nil {
						t.Errorf("final page has next cursor %q", *page.NextCursor)
					}
				} else {
					if page.NextCursor == nil || *page.NextCursor == "" || *page.NextCursor == input.Cursor {
						t.Fatalf("page at offset %d has missing or repeated cursor", offset)
					}
					input.Cursor = *page.NextCursor
				}
			}
		})
	}
}
