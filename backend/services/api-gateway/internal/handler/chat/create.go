package chat

import (
	"net/http"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h Handler) createForMatch(w http.ResponseWriter, r *http.Request) {
	var input struct {
		MatchID string `json:"matchId"`
	}
	fields, err := httpinput.DecodeObject(w, r, 16*1024, &input)
	if err != nil {
		httpresponse.BadRequest(w, r, err.Error())
		return
	}
	if len(fields) != 1 || fields["matchId"] == nil || !httpinput.IsUUID(input.MatchID) {
		httpresponse.BadRequest(w, r, "Требуется единственное поле matchId в формате UUID.")
		return
	}
	if h.Backend == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	item, created, err := h.Backend.CreateChatForMatch(r.Context(), middleware.UserID(r.Context()), input.MatchID)
	if status.Code(err) == codes.PermissionDenied {
		httpresponse.NotFound(w, r)
		return
	}
	if err != nil {
		httpresponse.RPCError(w, r, err, http.StatusBadRequest, http.StatusUnauthorized, http.StatusNotFound, http.StatusConflict)
		return
	}
	item, ok := item.forResponse()
	if !ok || item.MatchID == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	responseStatus := http.StatusOK
	if created {
		responseStatus = http.StatusCreated
	}
	httpresponse.JSON(w, responseStatus, item)
}
