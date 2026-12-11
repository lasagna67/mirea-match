package match

import (
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h Handler) listConfirmed(w http.ResponseWriter, r *http.Request) {
	pagination, err := readPagination(r.URL.RawQuery)
	if err != nil {
		httpresponse.BadRequest(w, r, err.Error())
		return
	}
	if h.Backend == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	page, err := h.Backend.ListConfirmedMatches(r.Context(), middleware.UserID(r.Context()), pagination)
	if err != nil {
		httpresponse.RPCError(w, r, err, http.StatusBadRequest, http.StatusUnauthorized)
		return
	}
	items := make([]Match, 0, len(page.Items))
	for _, item := range page.Items {
		if item.Status != "CONFIRMED" || !item.complete() {
			httpresponse.Unavailable(w, r)
			return
		}
		item.MatchedAt = item.MatchedAt.UTC()
		items = append(items, item)
	}
	page.Items = items
	httpresponse.JSON(w, http.StatusOK, page)
}

func (h Handler) get(w http.ResponseWriter, r *http.Request) {
	matchID := r.PathValue("matchId")
	if !httpinput.IsUUID(matchID) {
		httpresponse.NotFound(w, r)
		return
	}
	if h.Backend == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	item, err := h.Backend.GetMatch(r.Context(), middleware.UserID(r.Context()), matchID)
	if status.Code(err) == codes.PermissionDenied {
		httpresponse.NotFound(w, r)
		return
	}
	if err != nil {
		httpresponse.RPCError(w, r, err, http.StatusUnauthorized, http.StatusNotFound)
		return
	}
	if !strings.EqualFold(item.MatchID, matchID) || !item.complete() {
		httpresponse.Unavailable(w, r)
		return
	}
	item.MatchedAt = item.MatchedAt.UTC()
	httpresponse.JSON(w, http.StatusOK, item)
}

func (m Match) complete() bool {
	if !httpinput.IsUUID(m.MatchID) || !httpinput.IsUUID(m.Participant.UserID) ||
		m.Participant.DisplayName == "" || m.MatchedAt.IsZero() ||
		(m.Status != "CONFIRMED" && m.Status != "CANCELED") {
		return false
	}
	switch m.ChatStatus {
	case "READY":
		return m.ChatID != nil && httpinput.IsUUID(*m.ChatID)
	case "PENDING":
		return m.ChatID == nil
	default:
		return false
	}
}

func readPagination(raw string) (Pagination, error) {
	values, err := url.ParseQuery(raw)
	if err != nil {
		return Pagination{}, errors.New("Некорректная строка запроса.")
	}
	return httpinput.ParsePagination(values)
}
