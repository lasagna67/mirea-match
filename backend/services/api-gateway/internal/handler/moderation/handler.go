package moderation

import (
	"context"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
	"net/http"
	"time"
)

type Backend interface {
	CreateReport(ctx context.Context, reporterID string, input CreateReportInput) (ReportReceipt, error)
	ListReports(ctx context.Context, adminID string, query ReportQuery) (ReportPage, error)
	GetReport(ctx context.Context, adminID, reportID string) (AdminReport, error)
	UpdateReportStatus(ctx context.Context, adminID, reportID string, input UpdateStatusInput) (AdminReport, error)
}

type Handler struct {
	Backend Backend
}

func (h Handler) RegisterRoutes(mux *http.ServeMux) {
	limiter := newReportLimiter(time.Now)
	mux.HandleFunc("POST /api/v1/reports", middleware.RequireCSRF(func(w http.ResponseWriter, r *http.Request) {
		h.create(w, r, limiter)
	}))
	mux.HandleFunc("GET /api/v1/admin/reports", middleware.RequireAdmin(h.list))
	mux.HandleFunc("GET /api/v1/admin/reports/{reportId}", middleware.RequireAdmin(h.get))
	mux.HandleFunc("PATCH /api/v1/admin/reports/{reportId}", middleware.RequireAdmin(middleware.RequireCSRF(h.update)))
}
