package event

import (
	"context"
	"net/http"
	"net/url"
	"slices"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
)

func (h Handler) listMembers(w http.ResponseWriter, r *http.Request) {
	eventID := r.PathValue("eventId")
	if !httpinput.IsUUID(eventID) {
		httpresponse.BadRequest(w, r, "eventId должен быть UUID.")
		return
	}
	values, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		httpresponse.BadRequest(w, r, "Некорректная строка запроса.")
		return
	}
	pagination, err := httpinput.ParsePagination(values)
	if err != nil {
		httpresponse.BadRequest(w, r, err.Error())
		return
	}
	if h.Backend == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	page, err := h.Backend.ListEventMembers(r.Context(), middleware.UserID(r.Context()), eventID, pagination)
	if err != nil {
		httpresponse.RPCError(w, r, err, http.StatusBadRequest, http.StatusUnauthorized, http.StatusNotFound)
		return
	}
	if page.NextCursor != nil && !validText(*page.NextCursor, 2048) {
		httpresponse.Unavailable(w, r)
		return
	}
	items := make([]Member, 0, len(page.Items))
	for _, member := range page.Items {
		if !member.User.valid() || member.JoinedAt.IsZero() {
			httpresponse.Unavailable(w, r)
			return
		}
		member.JoinedAt = member.JoinedAt.UTC()
		items = append(items, member)
	}
	page.Items = items
	httpresponse.JSON(w, http.StatusOK, page)
}

func (h Handler) join(w http.ResponseWriter, r *http.Request) {
	h.changeMembership(w, r, Backend.JoinEvent)
}

func (h Handler) leave(w http.ResponseWriter, r *http.Request) {
	h.changeMembership(w, r, Backend.LeaveEvent)
}

func (h Handler) rejectMember(w http.ResponseWriter, r *http.Request) {
	if !slices.Contains(middleware.Roles(r.Context()), "TEACHER") {
		httpresponse.Forbidden(w, r)
		return
	}
	eventID, studentID := r.PathValue("eventId"), r.PathValue("studentId")
	if !httpinput.IsUUID(eventID) || !httpinput.IsUUID(studentID) {
		httpresponse.BadRequest(w, r, "eventId и studentId должны быть UUID.")
		return
	}
	if h.Backend == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	if err := h.Backend.RejectEventMember(r.Context(), middleware.UserID(r.Context()), eventID, studentID); err != nil {
		httpresponse.RPCError(w, r, err, http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

func (h Handler) changeMembership(w http.ResponseWriter, r *http.Request, change func(Backend, context.Context, string, string) error) {
	eventID := r.PathValue("eventId")
	if !httpinput.IsUUID(eventID) {
		httpresponse.NotFound(w, r)
		return
	}
	if h.Backend == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	if err := change(h.Backend, r.Context(), middleware.UserID(r.Context()), eventID); err != nil {
		httpresponse.RPCError(w, r, err, http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusConflict)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}
