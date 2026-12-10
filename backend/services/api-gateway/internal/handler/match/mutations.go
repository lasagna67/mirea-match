package match

import (
	"context"
	"net/http"
	"strings"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
)

type DismissalBackend interface {
	// DismissIncomingLike hides the incoming like without changing the swipe.
	DismissIncomingLike(ctx context.Context, userID, fromUserID string) error
}

type CancellationBackend interface {
	CancelMatch(ctx context.Context, userID, matchID string) (Match, error)
}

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

func (h Handler) cancelMatch(w http.ResponseWriter, r *http.Request) {
	matchID := r.PathValue("matchId")
	if !httpinput.IsUUID(matchID) {
		httpresponse.BadRequest(w, r, "Некорректный matchId.")
		return
	}
	var input struct {
		Status *string `json:"status"`
	}
	fields, err := httpinput.DecodeObject(w, r, 16*1024, &input)
	if err != nil {
		httpresponse.BadRequest(w, r, err.Error())
		return
	}
	if len(fields) != 1 || fields["status"] == nil || input.Status == nil {
		httpresponse.BadRequest(w, r, "Требуется единственное строковое поле status.")
		return
	}
	if *input.Status != "CANCELED" {
		httpresponse.ValidationError(w, r, "status")
		return
	}
	item, err := h.Cancellations.CancelMatch(r.Context(), middleware.UserID(r.Context()), matchID)
	if err != nil {
		httpresponse.RPCError(w, r, err, http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden,
			http.StatusNotFound, http.StatusConflict, http.StatusUnprocessableEntity)
		return
	}
	if item.Status != "CANCELED" || !strings.EqualFold(item.MatchID, matchID) || !item.complete() {
		httpresponse.Unavailable(w, r)
		return
	}
	item.MatchedAt = item.MatchedAt.UTC()
	httpresponse.JSON(w, http.StatusOK, item)
}
