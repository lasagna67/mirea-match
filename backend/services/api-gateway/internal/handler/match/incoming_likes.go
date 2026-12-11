package match

import (
	"net/http"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
)

type IncomingLike struct {
	Sender    UserPreview `json:"sender"`
	CreatedAt time.Time   `json:"createdAt"`
}

type IncomingLikePage struct {
	Items      []IncomingLike `json:"items"`
	NextCursor *string        `json:"nextCursor"`
}

func (h Handler) listIncomingLikes(w http.ResponseWriter, r *http.Request) {
	pagination, err := readPagination(r.URL.RawQuery)
	if err != nil {
		httpresponse.BadRequest(w, r, err.Error())
		return
	}
	if h.Backend == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	page, err := h.Backend.ListIncomingLikes(r.Context(), middleware.UserID(r.Context()), pagination)
	if err != nil {
		httpresponse.RPCError(w, r, err, http.StatusBadRequest, http.StatusUnauthorized, http.StatusNotFound)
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
