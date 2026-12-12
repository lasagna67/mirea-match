package event

import (
	"net/http"
	"strings"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
)

func (h Handler) openMemberChat(w http.ResponseWriter, r *http.Request) {
	eventID, studentID := r.PathValue("eventId"), r.PathValue("studentId")
	if !httpinput.IsUUID(eventID) || !httpinput.IsUUID(studentID) {
		httpresponse.BadRequest(w, r, "eventId и studentId должны быть UUID.")
		return
	}
	if h.MemberChat == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	result, created, err := h.MemberChat.OpenMemberChat(r.Context(), middleware.UserID(r.Context()), eventID, studentID)
	if err != nil {
		httpresponse.RPCError(w, r, err, http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound)
		return
	}
	result, ok := result.ForResponse()
	if !ok || (result.MatchID == nil && result.EventID == "") || !strings.EqualFold(result.Participant.UserID, studentID) ||
		created && (result.MatchID != nil || !strings.EqualFold(result.EventID, eventID)) {
		httpresponse.Unavailable(w, r)
		return
	}
	responseStatus := http.StatusOK
	if created {
		w.Header().Set("Location", "/api/v1/chats/"+result.ChatID)
		responseStatus = http.StatusCreated
	}
	httpresponse.JSON(w, responseStatus, result)
}
