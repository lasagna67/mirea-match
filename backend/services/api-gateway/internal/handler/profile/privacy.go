package profile

import (
	"bytes"
	"net/http"
	"sort"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
)

type PrivacyChanges struct {
	DiscoveryEnabled  *bool   `json:"discoveryEnabled"`
	ShowAcademicGroup *bool   `json:"showAcademicGroup"`
	ProfileAccess     *string `json:"profileAccess"`
	DiscoveryPaused   *bool   `json:"discoveryPaused"`
}

func (h Handler) updatePrivacy(w http.ResponseWriter, r *http.Request) {
	var changes PrivacyChanges
	fields, ok := readJSONFields(w, r, &changes)
	if !ok {
		return
	}
	if len(fields) == 0 {
		httpresponse.ValidationError(w, r)
		return
	}
	var invalid []string
	for name, value := range fields {
		switch name {
		case "discoveryEnabled", "showAcademicGroup", "profileAccess", "discoveryPaused":
		default:
			httpresponse.BadRequest(w, r, "Запрос содержит неизвестное поле.")
			return
		}
		if bytes.Equal(value, []byte("null")) {
			invalid = append(invalid, name)
		}
	}
	if changes.ProfileAccess != nil && *changes.ProfileAccess != "LINKS" && *changes.ProfileAccess != "MATCHES_ONLY" {
		invalid = append(invalid, "profileAccess")
	}
	if len(invalid) != 0 {
		sort.Strings(invalid)
		httpresponse.ValidationError(w, r, invalid...)
		return
	}
	if h.Backend == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	result, err := h.Backend.UpdatePrivacy(r.Context(), middleware.UserID(r.Context()), changes)
	if err != nil {
		httpresponse.RPCError(w, r, err, http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden,
			http.StatusNotFound, http.StatusUnprocessableEntity)
		return
	}
	httpresponse.JSON(w, http.StatusOK, result)
}
