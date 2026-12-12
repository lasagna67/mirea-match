package notification

import (
	"net/http"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
)

func (h Handler) markRead(w http.ResponseWriter, r *http.Request) {
	notificationID := r.PathValue("notificationId")
	if !httpinput.IsUUID(notificationID) {
		httpresponse.NotFound(w, r)
		return
	}
	if h.markNotificationRead == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	if err := h.markNotificationRead(r.Context(), middleware.UserID(r.Context()), notificationID); err != nil {
		httpresponse.RPCError(w, r, err, http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}
