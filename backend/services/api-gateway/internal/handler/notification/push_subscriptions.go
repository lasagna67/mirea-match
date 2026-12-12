package notification

import (
	"encoding/json"
	"net/http"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
)

const maxPushSubscriptionBody = 8 * 1024

func (h Handler) upsertPush(w http.ResponseWriter, r *http.Request) {
	var input PushSubscriptionInput
	fields, err := httpinput.DecodeObject(w, r, maxPushSubscriptionBody, &input)
	if err != nil {
		httpresponse.BadRequest(w, r, err.Error())
		return
	}
	for name := range fields {
		if name != "endpoint" && name != "keys" {
			httpresponse.BadRequest(w, r, "Запрос содержит неизвестное поле.")
			return
		}
	}
	if input.Keys == nil {
		httpresponse.ValidationError(w, r, "keys")
		return
	}
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(fields["keys"], &keys); err != nil {
		httpresponse.BadRequest(w, r, "Неверный формат ключей подписки.")
		return
	}
	for name := range keys {
		if name != "p256dh" && name != "auth" {
			httpresponse.BadRequest(w, r, "Ключи подписки содержат неизвестное поле.")
			return
		}
	}
	if h.upsertPushSubscription == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	receipt, err := h.upsertPushSubscription(r.Context(), middleware.UserID(r.Context()), input)
	if err != nil {
		httpresponse.RPCError(w, r, err, http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden,
			http.StatusConflict, http.StatusUnprocessableEntity)
		return
	}
	httpresponse.JSON(w, http.StatusOK, receipt)
}

func (h Handler) deletePush(w http.ResponseWriter, r *http.Request) {
	subscriptionID := r.PathValue("subscriptionId")
	if !httpinput.IsUUID(subscriptionID) {
		httpresponse.NotFound(w, r)
		return
	}
	if h.deletePushSubscription == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	if err := h.deletePushSubscription(r.Context(), middleware.UserID(r.Context()), subscriptionID); err != nil {
		httpresponse.RPCError(w, r, err, http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}
