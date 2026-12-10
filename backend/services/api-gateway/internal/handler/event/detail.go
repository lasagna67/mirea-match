package event

import (
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
)

type Detail struct {
	Card
	Description string `json:"description"`
}

func (h Handler) get(w http.ResponseWriter, r *http.Request) {
	eventID := r.PathValue("eventId")
	if !httpinput.IsUUID(eventID) {
		httpresponse.NotFound(w, r)
		return
	}
	if h.Backend == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	result, err := h.Backend.GetEvent(r.Context(), middleware.UserID(r.Context()), eventID)
	if err != nil {
		httpresponse.RPCError(w, r, err, http.StatusUnauthorized, http.StatusNotFound)
		return
	}
	if !result.valid() || !strings.EqualFold(result.EventID, eventID) {
		httpresponse.Unavailable(w, r)
		return
	}
	httpresponse.JSON(w, http.StatusOK, result)
}

func (d Detail) valid() bool {
	return d.Card.valid() && validText(d.Description, 1500)
}

func validText(text string, maxLength int) bool {
	return text != "" && utf8.ValidString(text) && utf8.RuneCountInString(text) <= maxLength
}
