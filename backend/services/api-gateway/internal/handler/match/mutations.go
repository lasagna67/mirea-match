package match

import (
	"net/http"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
)

func (h Handler) dismissIncomingLike(w http.ResponseWriter, r *http.Request) {
	fromUserID := r.PathValue("fromUserId")
	if !httpinput.IsUUID(fromUserID) {
		httpresponse.NotFound(w, r)
		return
	}
	if err := h.Dismissals.DismissIncomingLike(r.Context(), middleware.UserID(r.Context()), fromUserID); err != nil {
		httpresponse.RPCError(w, r, err, http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}
