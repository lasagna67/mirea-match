package event

import (
	"net/http"
	"strings"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
)

const maxWriteBody = 32 * 1024

func (h Handler) create(w http.ResponseWriter, r *http.Request) {
	var key *string
	if keys := r.Header.Values("Idempotency-Key"); len(keys) != 0 {
		if len(keys) != 1 || strings.TrimSpace(keys[0]) == "" || !validText(keys[0], 128) {
			httpresponse.BadRequest(w, r, "Idempotency-Key должен иметь одно непустое значение длиной до 128 символов.")
			return
		}
		key = &keys[0]
	}
	changes, ok := readChanges(w, r, true)
	if !ok {
		return
	}
	if h.Backend == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	input := CreateInput{
		Title: *changes.Title, Description: *changes.Description,
		Date: *changes.Date, TagIDs: changes.TagIDs, IdempotencyKey: key,
	}
	actor := middleware.UserID(r.Context())
	result, err := h.Backend.CreateEvent(r.Context(), actor, input)
	if err != nil {
		httpresponse.RPCError(w, r, err, http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden,
			http.StatusConflict, http.StatusUnprocessableEntity, http.StatusTooManyRequests)
		return
	}
	if !result.valid() || !strings.EqualFold(result.Organizer.UserID, actor) {
		httpresponse.Unavailable(w, r)
		return
	}
	w.Header().Set("Location", "/api/v1/events/"+result.EventID)
	httpresponse.JSON(w, http.StatusCreated, result)
}

func (h Handler) update(w http.ResponseWriter, r *http.Request) {
	eventID := r.PathValue("eventId")
	if !httpinput.IsUUID(eventID) {
		httpresponse.BadRequest(w, r, "eventId должен быть UUID.")
		return
	}
	input, ok := readChanges(w, r, false)
	if !ok {
		return
	}
	if h.Backend == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	actor := middleware.UserID(r.Context())
	result, err := h.Backend.UpdateEvent(r.Context(), actor, eventID, input)
	if err != nil {
		httpresponse.RPCError(w, r, err, http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden,
			http.StatusNotFound, http.StatusConflict, http.StatusUnprocessableEntity)
		return
	}
	if !result.valid() || !strings.EqualFold(result.EventID, eventID) || !strings.EqualFold(result.Organizer.UserID, actor) {
		httpresponse.Unavailable(w, r)
		return
	}
	httpresponse.JSON(w, http.StatusOK, result)
}

func readChanges(w http.ResponseWriter, r *http.Request, create bool) (UpdateInput, bool) {
	var input UpdateInput
	fields, err := httpinput.DecodeObject(w, r, maxWriteBody, &input)
	if err != nil {
		httpresponse.BadRequest(w, r, err.Error())
		return UpdateInput{}, false
	}
	for name := range fields {
		switch name {
		case "title", "description", "date", "tagIds":
		default:
			httpresponse.BadRequest(w, r, "Запрос содержит неизвестное поле.")
			return UpdateInput{}, false
		}
	}
	if !create && len(fields) == 0 {
		httpresponse.ValidationError(w, r)
		return UpdateInput{}, false
	}
	var invalid []string
	for _, field := range []struct {
		name  string
		value *string
		limit int
	}{
		{"title", input.Title, 120},
		{"description", input.Description, 1500},
	} {
		if (create || fields[field.name] != nil) && (field.value == nil || !validText(*field.value, field.limit)) {
			invalid = append(invalid, field.name)
		}
	}
	if create || fields["date"] != nil {
		if input.Date == nil {
			invalid = append(invalid, "date")
		} else if _, err := time.Parse(time.DateOnly, *input.Date); err != nil {
			invalid = append(invalid, "date")
		}
	}
	if fields["tagIds"] != nil && (input.TagIDs == nil || len(*input.TagIDs) > 10 || !validTagIDs(*input.TagIDs)) {
		invalid = append(invalid, "tagIds")
	}
	if len(invalid) != 0 {
		httpresponse.ValidationError(w, r, invalid...)
		return UpdateInput{}, false
	}
	return input, true
}

func (h Handler) deleteEvent(w http.ResponseWriter, r *http.Request) {
	eventID := r.PathValue("eventId")
	if !httpinput.IsUUID(eventID) {
		httpresponse.BadRequest(w, r, "eventId должен быть UUID.")
		return
	}
	if h.Backend == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	actor := middleware.UserID(r.Context())
	if err := h.Backend.DeleteEvent(r.Context(), actor, eventID); err != nil {
		httpresponse.RPCError(w, r, err, http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden,
			http.StatusNotFound, http.StatusConflict, http.StatusUnprocessableEntity)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
