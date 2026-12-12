package notification

import (
	"encoding/json"
	"net/http"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
)

const maxSettingsBody = 4 * 1024

func (h Handler) listSettings(w http.ResponseWriter, r *http.Request) {
	if h.listNotificationSettings == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	settings, err := h.listNotificationSettings(r.Context(), middleware.UserID(r.Context()))
	if err != nil {
		httpresponse.RPCError(w, r, err, http.StatusUnauthorized)
		return
	}
	httpresponse.JSON(w, http.StatusOK, settings)
}

func (h Handler) setEnabled(w http.ResponseWriter, r *http.Request) {
	categoryCode := r.PathValue("categoryCode")
	if !categoryCodePattern.MatchString(categoryCode) {
		httpresponse.ValidationError(w, r, "categoryCode")
		return
	}
	fields, err := httpinput.DecodeObject(w, r, maxSettingsBody, new(struct{}))
	if err != nil {
		httpresponse.BadRequest(w, r, err.Error())
		return
	}
	var enabled *bool
	if value, ok := fields["enabled"]; ok {
		if err := json.Unmarshal(value, &enabled); err != nil {
			httpresponse.BadRequest(w, r, "Параметр enabled должен быть логическим значением.")
			return
		}
	}
	if enabled == nil {
		httpresponse.ValidationError(w, r, "enabled")
		return
	}
	if h.setNotificationEnabled == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	setting, err := h.setNotificationEnabled(r.Context(), middleware.UserID(r.Context()), categoryCode, *enabled)
	if err != nil {
		httpresponse.RPCError(w, r, err, http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden,
			http.StatusNotFound, http.StatusUnprocessableEntity)
		return
	}
	httpresponse.JSON(w, http.StatusOK, setting)
}
