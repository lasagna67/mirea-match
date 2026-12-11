package service

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/lasagna67/mirea-match/backend/services/moderation/internal/domain"
)

type mockRepository struct {
	create func(*domain.Report) (*domain.Report, error)
	get    func(uuid.UUID) (*domain.Report, error)
	update func(uuid.UUID, domain.ReportStatus, domain.ReportStatus) (*domain.Report, error)
	list   func(ListReportsParams) ([]*domain.Report, error)
	calls  [4]int
}

var _ Repository = (*mockRepository)(nil)

func (m *mockRepository) CreateReport(_ context.Context, report *domain.Report) (*domain.Report, error) {
	m.calls[0]++
	return m.create(report)
}

func (m *mockRepository) GetReport(_ context.Context, id uuid.UUID) (*domain.Report, error) {
	m.calls[1]++
	return m.get(id)
}

func (m *mockRepository) UpdateReportStatus(_ context.Context, id uuid.UUID, previous, next domain.ReportStatus) (*domain.Report, error) {
	m.calls[2]++
	return m.update(id, previous, next)
}

func (m *mockRepository) ListReports(_ context.Context, params ListReportsParams) ([]*domain.Report, error) {
	m.calls[3]++
	return m.list(params)
}

func TestServiceCreateReport(t *testing.T) {
	failure := errors.New("database unavailable")
	valid := CreateReportInput{ReporterID: uuid.New(), ReportedID: uuid.New(), ReasonCode: domain.ReportReasonSpam, Description: "details"}
	for _, tc := range []struct {
		name             string
		input            CreateReportInput
		repoErr, wantErr error
		calls            int
	}{
		{"success", valid, nil, nil, 1},
		{"invalid", CreateReportInput{}, nil, domain.ErrInvalidReport, 0},
		{"repository error", valid, failure, failure, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wantInput := domain.Report{ReporterID: valid.ReporterID, ReportedID: valid.ReportedID, ReasonCode: valid.ReasonCode, Description: valid.Description, Status: domain.ReportStatusOpen}
			stored := wantInput
			stored.ID, stored.CreatedAt, stored.UpdatedAt = uuid.New(), time.Unix(1, 0).UTC(), time.Unix(2, 0).UTC()
			var want *domain.Report
			if tc.wantErr == nil {
				want = &stored
			}
			repo := &mockRepository{create: func(report *domain.Report) (*domain.Report, error) {
				if *report != wantInput {
					t.Errorf("repository input = %+v, want %+v", *report, wantInput)
				}
				return want, tc.repoErr
			}}
			got, err := New(repo).CreateReport(t.Context(), tc.input)
			if !errors.Is(err, tc.wantErr) || !reflect.DeepEqual(got, want) || repo.calls != [4]int{tc.calls, 0, 0, 0} {
				t.Errorf("CreateReport() = %+v, %v, calls %v; want %+v, %v, %d creates", got, err, repo.calls, want, tc.wantErr, tc.calls)
			}
		})
	}
}

func TestServiceGetReport(t *testing.T) {
	report := &domain.Report{ID: uuid.New(), Status: domain.ReportStatusOpen}
	failure := errors.New("database unavailable")
	for _, tc := range []struct {
		name             string
		id               uuid.UUID
		want             *domain.Report
		repoErr, wantErr error
		calls            int
	}{
		{"success", report.ID, report, nil, nil, 1},
		{"empty ID", uuid.Nil, nil, nil, domain.ErrInvalidReport, 0},
		{"missing", report.ID, nil, domain.ErrReportNotFound, domain.ErrReportNotFound, 1},
		{"repository error", report.ID, nil, failure, failure, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &mockRepository{get: func(id uuid.UUID) (*domain.Report, error) {
				if id != tc.id {
					t.Errorf("repository ID = %v, want %v", id, tc.id)
				}
				return tc.want, tc.repoErr
			}}
			got, err := New(repo).GetReport(t.Context(), tc.id)
			if !errors.Is(err, tc.wantErr) || !reflect.DeepEqual(got, tc.want) || repo.calls != [4]int{0, tc.calls, 0, 0} {
				t.Errorf("GetReport() = %+v, %v, calls %v; want %+v, %v, %d gets", got, err, repo.calls, tc.want, tc.wantErr, tc.calls)
			}
		})
	}
}

func TestServiceUpdateReportStatus(t *testing.T) {
	id := uuid.New()
	failure := errors.New("database unavailable")
	const open, review, resolved = domain.ReportStatusOpen, domain.ReportStatusInReview, domain.ReportStatusResolved
	for _, tc := range []struct {
		name                       string
		id                         uuid.UUID
		from, to                   domain.ReportStatus
		getErr, updateErr, wantErr error
		gets, updates              int
	}{
		{"success", id, open, review, nil, nil, nil, 1, 1},
		{"empty ID", uuid.Nil, open, review, nil, nil, domain.ErrInvalidReport, 0, 0},
		{"unknown status", id, open, "unknown", nil, nil, domain.ErrInvalidStatus, 0, 0},
		{"missing", id, open, review, domain.ErrReportNotFound, nil, domain.ErrReportNotFound, 1, 0},
		{"forbidden", id, resolved, review, nil, nil, domain.ErrInvalidStatusTransition, 1, 0},
		{"same", id, resolved, resolved, nil, nil, nil, 1, 0},
		{"conflict", id, open, review, nil, domain.ErrReportConflict, domain.ErrReportConflict, 1, 1},
		{"get error", id, open, review, failure, nil, failure, 1, 0},
		{"update error", id, open, review, nil, failure, failure, 1, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			current := domain.Report{ID: id, Status: tc.from, UpdatedAt: time.Unix(1, 0).UTC()}
			updated := current
			updated.Status, updated.UpdatedAt = tc.to, time.Unix(2, 0).UTC()
			repo := &mockRepository{
				get: func(gotID uuid.UUID) (*domain.Report, error) {
					if gotID != tc.id {
						t.Errorf("get ID = %v, want %v", gotID, tc.id)
					}
					if tc.getErr != nil {
						return nil, tc.getErr
					}
					copy := current
					return &copy, nil
				},
				update: func(gotID uuid.UUID, from, to domain.ReportStatus) (*domain.Report, error) {
					if gotID != tc.id || from != tc.from || to != tc.to {
						t.Errorf("update arguments = %v, %q, %q; want %v, %q, %q", gotID, from, to, tc.id, tc.from, tc.to)
					}
					return &updated, tc.updateErr
				},
			}
			var want *domain.Report
			if tc.wantErr == nil {
				want = &current
				if tc.updates == 1 {
					want = &updated
				}
			}
			got, err := New(repo).UpdateReportStatus(t.Context(), UpdateReportStatusInput{ReportID: tc.id, Status: tc.to})
			if !errors.Is(err, tc.wantErr) || !reflect.DeepEqual(got, want) || repo.calls != [4]int{0, tc.gets, tc.updates, 0} {
				t.Errorf("UpdateReportStatus() = %+v, %v, calls %v; want %+v, %v, %d gets and %d updates", got, err, repo.calls, want, tc.wantErr, tc.gets, tc.updates)
			}
		})
	}
}

func TestServiceListReports(t *testing.T) {
	open, invalid := domain.ReportStatusOpen, domain.ReportStatus("unknown")
	cursor := ReportCursor{ID: uuid.New(), CreatedAt: time.Unix(4, 123456000).UTC()}
	encoded, err := encodeCursor(cursor)
	if err != nil {
		t.Fatal(err)
	}
	first := &domain.Report{ID: uuid.New(), CreatedAt: time.Unix(3, 0).UTC()}
	last := &domain.Report{ID: uuid.New(), CreatedAt: time.Unix(2, 0).UTC()}
	extra := &domain.Report{ID: uuid.New(), CreatedAt: time.Unix(1, 0).UTC()}
	failure := errors.New("database unavailable")
	for _, tc := range []struct {
		name             string
		input            ListReportsInput
		params           ListReportsParams
		items, wantItems []*domain.Report
		next             *domain.Report
		repoErr, wantErr error
	}{
		{name: "empty and default limit", params: ListReportsParams{Limit: 21}},
		{name: "unfiltered", params: ListReportsParams{Limit: 21}, items: []*domain.Report{first, last}, wantItems: []*domain.Report{first, last}},
		{name: "status filter", input: ListReportsInput{Status: &open}, params: ListReportsParams{Status: &open, Limit: 21}, items: []*domain.Report{first}, wantItems: []*domain.Report{first}},
		{name: "minimum limit and exactly one item", input: ListReportsInput{Limit: 1}, params: ListReportsParams{Limit: 2}, items: []*domain.Report{first}, wantItems: []*domain.Report{first}},
		{name: "maximum limit", input: ListReportsInput{Limit: 100}, params: ListReportsParams{Limit: 101}},
		{name: "negative limit", input: ListReportsInput{Limit: -1}, wantErr: domain.ErrInvalidLimit},
		{name: "excessive limit", input: ListReportsInput{Limit: 101}, wantErr: domain.ErrInvalidLimit},
		{name: "invalid status", input: ListReportsInput{Status: &invalid}, wantErr: domain.ErrInvalidStatus},
		{name: "invalid cursor", input: ListReportsInput{Cursor: "!"}, wantErr: domain.ErrInvalidCursor},
		{name: "next page", input: ListReportsInput{Cursor: encoded, Limit: 2}, params: ListReportsParams{Cursor: &cursor, Limit: 3}, items: []*domain.Report{first, last, extra}, wantItems: []*domain.Report{first, last}, next: last},
		{name: "repository error", params: ListReportsParams{Limit: 21}, repoErr: failure, wantErr: failure},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &mockRepository{list: func(params ListReportsParams) ([]*domain.Report, error) {
				if !reflect.DeepEqual(params, tc.params) {
					t.Errorf("repository params = %+v, want %+v", params, tc.params)
				}
				return tc.items, tc.repoErr
			}}
			got, err := New(repo).ListReports(t.Context(), tc.input)
			wantCalls := 0
			if tc.params.Limit != 0 {
				wantCalls = 1
			}
			if !errors.Is(err, tc.wantErr) || repo.calls != [4]int{0, 0, 0, wantCalls} {
				t.Fatalf("ListReports() error = %v, calls %v; want %v, %d lists", err, repo.calls, tc.wantErr, wantCalls)
			}
			if tc.wantErr != nil {
				if got != nil {
					t.Errorf("result on error = %+v", got)
				}
				return
			}
			if got == nil || !reflect.DeepEqual(got.Items, tc.wantItems) {
				t.Fatalf("ListReports() = %+v, want items %v", got, tc.wantItems)
			}
			if tc.next == nil {
				if got.NextCursor != nil {
					t.Errorf("unexpected next cursor %q", *got.NextCursor)
				}
				return
			}
			if got.NextCursor == nil || *got.NextCursor == "" {
				t.Fatal("missing next cursor")
			}
			next, err := decodeCursor(*got.NextCursor)
			want := &ReportCursor{ID: tc.next.ID, CreatedAt: tc.next.CreatedAt}
			if err != nil || !reflect.DeepEqual(next, want) {
				t.Errorf("next cursor = %+v, %v; want %+v", next, err, want)
			}
		})
	}
}
