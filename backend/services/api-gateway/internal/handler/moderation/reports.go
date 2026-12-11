package moderation

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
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

var reasonPattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,63}$`)

const (
	maxReportBody              = 32 * 1024
	maxReportDescriptionLength = 1000
	maxResolutionNoteLength    = 2000
)

func (h Handler) RegisterRoutes(mux *http.ServeMux) {
	limiter := newReportLimiter(time.Now)
	mux.HandleFunc("POST /api/v1/reports", middleware.RequireCSRF(func(w http.ResponseWriter, r *http.Request) {
		h.create(w, r, limiter)
	}))
	mux.HandleFunc("GET /api/v1/admin/reports", middleware.RequireAdmin(h.list))
	mux.HandleFunc("GET /api/v1/admin/reports/{reportId}", middleware.RequireAdmin(h.get))
	mux.HandleFunc("PATCH /api/v1/admin/reports/{reportId}", middleware.RequireAdmin(middleware.RequireCSRF(h.update)))
}

func (h Handler) create(w http.ResponseWriter, r *http.Request, limiter *reportLimiter) {
	var input CreateReportInput
	fields, err := httpinput.DecodeObject(w, r, maxReportBody, &input)
	if err != nil {
		httpresponse.BadRequest(w, r, err.Error())
		return
	}
	for name := range fields {
		switch name {
		case "targetUserId", "reasonCode", "description":
		default:
			httpresponse.BadRequest(w, r, "Запрос содержит неизвестное поле.")
			return
		}
	}
	var invalid []string
	if !httpinput.IsUUID(input.TargetUserID) {
		invalid = append(invalid, "targetUserId")
	}
	if !reasonPattern.MatchString(input.ReasonCode) {
		invalid = append(invalid, "reasonCode")
	}
	if _, exists := fields["description"]; exists && !validTextLength(input.Description, maxReportDescriptionLength) {
		invalid = append(invalid, "description")
	}
	if len(invalid) != 0 {
		httpresponse.ValidationError(w, r, invalid...)
		return
	}
	if h.Backend == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	reporterID := middleware.UserID(r.Context())
	if retry := limiter.reserve(strings.ToLower(reporterID)); retry > 0 {
		seconds := int64((retry + time.Second - 1) / time.Second)
		httpresponse.TooManyRequests(w, r, seconds)
		return
	}
	receipt, err := h.Backend.CreateReport(r.Context(), reporterID, input)
	if err != nil {
		httpresponse.RPCError(w, r, err, http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden,
			http.StatusNotFound, http.StatusUnprocessableEntity, http.StatusTooManyRequests)
		return
	}
	if !receipt.valid() {
		httpresponse.Unavailable(w, r)
		return
	}
	receipt.CreatedAt = receipt.CreatedAt.UTC()
	httpresponse.JSON(w, http.StatusCreated, receipt)
}

func (h Handler) list(w http.ResponseWriter, r *http.Request) {
	query, err := readReportQuery(r.URL.RawQuery)
	if err != nil {
		httpresponse.BadRequest(w, r, err.Error())
		return
	}
	if h.Backend == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	page, err := h.Backend.ListReports(r.Context(), middleware.UserID(r.Context()), query)
	if err != nil {
		httpresponse.RPCError(w, r, err, http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden)
		return
	}
	items := make([]AdminReport, 0, len(page.Items))
	for _, report := range page.Items {
		normalized, ok := report.forResponse()
		if !ok {
			httpresponse.Unavailable(w, r)
			return
		}
		items = append(items, normalized)
	}
	page.Items = items
	httpresponse.JSON(w, http.StatusOK, page)
}

func (h Handler) get(w http.ResponseWriter, r *http.Request) {
	reportID := r.PathValue("reportId")
	if !httpinput.IsUUID(reportID) {
		httpresponse.NotFound(w, r)
		return
	}
	if h.Backend == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	report, err := h.Backend.GetReport(r.Context(), middleware.UserID(r.Context()), reportID)
	if err != nil {
		httpresponse.RPCError(w, r, err, http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound)
		return
	}
	writeReport(w, r, reportID, report)
}

func (h Handler) update(w http.ResponseWriter, r *http.Request) {
	reportID := r.PathValue("reportId")
	if !httpinput.IsUUID(reportID) {
		httpresponse.BadRequest(w, r, "reportId должен быть UUID.")
		return
	}
	var input UpdateStatusInput
	fields, err := httpinput.DecodeObject(w, r, maxReportBody, &input)
	if err != nil {
		httpresponse.BadRequest(w, r, err.Error())
		return
	}
	for name := range fields {
		if name != "status" && name != "resolutionNote" {
			httpresponse.BadRequest(w, r, "Запрос содержит неизвестное поле.")
			return
		}
	}
	var invalid []string
	if !validStatus(input.Status) {
		invalid = append(invalid, "status")
	}
	if _, exists := fields["resolutionNote"]; exists && !validTextLength(input.ResolutionNote, maxResolutionNoteLength) {
		invalid = append(invalid, "resolutionNote")
	}
	if len(invalid) != 0 {
		httpresponse.ValidationError(w, r, invalid...)
		return
	}
	if h.Backend == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	report, err := h.Backend.UpdateReportStatus(r.Context(), middleware.UserID(r.Context()), reportID, input)
	if err != nil {
		httpresponse.RPCError(w, r, err, http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden,
			http.StatusNotFound, http.StatusConflict, http.StatusUnprocessableEntity)
		return
	}
	writeReport(w, r, reportID, report)
}

func writeReport(w http.ResponseWriter, r *http.Request, reportID string, report AdminReport) {
	normalized, ok := report.forResponse()
	if !ok || !strings.EqualFold(normalized.ReportID, reportID) {
		httpresponse.Unavailable(w, r)
		return
	}
	httpresponse.JSON(w, http.StatusOK, normalized)
}

func readReportQuery(raw string) (ReportQuery, error) {
	values, err := url.ParseQuery(raw)
	if err != nil {
		return ReportQuery{}, errors.New("Некорректная строка запроса.")
	}
	pagination, err := httpinput.ParsePagination(values)
	if err != nil {
		return ReportQuery{}, err
	}
	if statuses, exists := values["status"]; exists && (len(statuses) != 1 || !validStatus(statuses[0])) {
		return ReportQuery{}, errors.New("Допустимые статусы: OPEN, IN_REVIEW, RESOLVED и DISMISSED.")
	}
	return ReportQuery{Status: values.Get("status"), Pagination: pagination}, nil
}

func validStatus(status string) bool {
	switch status {
	case "OPEN", "IN_REVIEW", "RESOLVED", "DISMISSED":
		return true
	default:
		return false
	}
}

func validTextLength(value *string, maxLength int) bool {
	return value != nil && utf8.RuneCountInString(*value) <= maxLength
}

func (r ReportReceipt) valid() bool {
	return httpinput.IsUUID(r.ReportID) && validStatus(r.Status) && !r.CreatedAt.IsZero()
}

func (r AdminReport) forResponse() (AdminReport, bool) {
	if !r.ReportReceipt.valid() || !httpinput.IsUUID(r.ReporterUserID) || !httpinput.IsUUID(r.TargetUserID) ||
		!reasonPattern.MatchString(r.ReasonCode) {
		return AdminReport{}, false
	}
	r.CreatedAt = r.CreatedAt.UTC()
	if r.UpdatedAt != nil {
		updatedAt := r.UpdatedAt.UTC()
		r.UpdatedAt = &updatedAt
	}
	return r, true
}
