package match

import (
	"net/http"
	"strings"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
)

type SwipeResult struct {
	TargetUserID string `json:"targetUserId"`
	Decision     string `json:"decision"`
	Match        *Match `json:"match"`
}

func (h Handler) applySwipe(w http.ResponseWriter, r *http.Request) {
	target := r.PathValue("targetUserId")
	if !httpinput.IsUUID(target) {
		httpresponse.BadRequest(w, r, "targetUserId должен быть UUID.")
		return
	}
	decision, ok := readSwipeDecision(w, r)
	if !ok {
		return
	}
	if h.Backend == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	item, err := h.Backend.ApplySwipe(r.Context(), middleware.UserID(r.Context()), target, decision)
	if err != nil {
		httpresponse.RPCError(w, r, err, http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden,
			http.StatusNotFound, http.StatusConflict, http.StatusUnprocessableEntity, http.StatusTooManyRequests)
		return
	}
	result := SwipeResult{TargetUserID: target, Decision: decision}
	if item != nil {
		if !item.complete() || item.Status != "CONFIRMED" || !strings.EqualFold(item.Participant.UserID, target) {
			httpresponse.Unavailable(w, r)
			return
		}
		confirmed := *item
		confirmed.MatchedAt = confirmed.MatchedAt.UTC()
		result.Match = &confirmed
	}
	httpresponse.JSON(w, http.StatusOK, result)
}

func readSwipeDecision(w http.ResponseWriter, r *http.Request) (string, bool) {
	var body struct {
		Decision string `json:"decision"`
	}
	fields, err := httpinput.DecodeObject(w, r, 4*1024, &body)
	if err != nil {
		httpresponse.BadRequest(w, r, err.Error())
		return "", false
	}
	if len(fields) > 1 || (len(fields) == 1 && fields["decision"] == nil) {
		httpresponse.BadRequest(w, r, "Запрос содержит неизвестное поле.")
		return "", false
	}
	if body.Decision != "LIKE" && body.Decision != "DISLIKE" {
		httpresponse.ValidationError(w, r, "decision")
		return "", false
	}
	return body.Decision, true
}
