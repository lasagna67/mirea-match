package match

import (
	"net/http"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
)

func (h Handler) listIncomingLikes(w http.ResponseWriter, r *http.Request) {
	pagination, err := readPagination(r.URL.RawQuery)
	if err != nil {
		httpresponse.BadRequest(w, r, err.Error())
		return
	}
	backend := h.swipeBackend()
	if backend == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	page, err := backend.ListIncomingLikes(r.Context(), middleware.UserID(r.Context()), pagination)
	if err != nil {
		httpresponse.RPCError(w, r, err, http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound)
		return
	}
	items := make([]IncomingLike, 0, len(page.Items))
	for _, item := range page.Items {
		if !httpinput.IsUUID(item.Sender.UserID) || item.Sender.DisplayName == "" || item.CreatedAt.IsZero() {
			httpresponse.Unavailable(w, r)
			return
		}
		item.CreatedAt = item.CreatedAt.UTC()
		items = append(items, item)
	}
	page.Items = items
	httpresponse.JSON(w, http.StatusOK, page)
}
