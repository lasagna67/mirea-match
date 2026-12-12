package notification

import (
	"errors"
	"net/http"
	"net/url"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
)

func (h Handler) list(w http.ResponseWriter, r *http.Request) {
	query, err := parseListQuery(r.URL.RawQuery)
	if err != nil {
		httpresponse.BadRequest(w, r, err.Error())
		return
	}
	if h.listNotifications == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	query.UserID = middleware.UserID(r.Context())
	page, err := h.listNotifications(r.Context(), query)
	if err != nil {
		httpresponse.RPCError(w, r, err, http.StatusBadRequest, http.StatusUnauthorized)
		return
	}
	httpresponse.JSON(w, http.StatusOK, page)
}

func parseListQuery(rawQuery string) (ListQuery, error) {
	values, err := url.ParseQuery(rawQuery)
	if err != nil {
		return ListQuery{}, errors.New("Некорректная строка запроса.")
	}
	query := ListQuery{}
	if unread, ok := values["unread"]; ok {
		if len(unread) != 1 || (unread[0] != "true" && unread[0] != "false") {
			return ListQuery{}, errors.New("Параметр unread должен иметь одно значение true или false.")
		}
		query.UnreadOnly = unread[0] == "true"
	}
	query.Pagination, err = httpinput.ParsePagination(values)
	return query, err
}
