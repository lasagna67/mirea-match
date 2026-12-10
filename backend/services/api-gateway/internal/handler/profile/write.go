package profile

import (
	"bytes"
	"net/http"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
)

// Changes preserves the difference between an omitted field and an empty value.
type Changes struct {
	FirstName          *string   `json:"firstName"`
	LastName           *string   `json:"lastName"`
	Institute          *string   `json:"institute"`
	Course             *int      `json:"course"`
	AcademicGroup      *string   `json:"academicGroup"`
	Bio                *string   `json:"bio"`
	TagIDs             *[]string `json:"tagIds"`
	GoalIDs            *[]string `json:"goalIds"`
	InterestedEventIDs *[]string `json:"interestedEventIds"`
}

func (h Handler) replaceOwn(w http.ResponseWriter, r *http.Request) {
	changes, ok := readChanges(w, r, true)
	if !ok {
		return
	}
	if h.Backend == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	userID := middleware.UserID(r.Context())
	result, created, err := h.Backend.ReplaceOwnProfile(r.Context(), userID, changes)
	if err != nil {
		httpresponse.RPCError(w, r, err, http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden,
			http.StatusConflict, http.StatusUnprocessableEntity)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	writeOwnProfile(w, r, userID, status, result)
}

func (h Handler) updateOwn(w http.ResponseWriter, r *http.Request) {
	changes, ok := readChanges(w, r, false)
	if !ok {
		return
	}
	if h.Backend == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	userID := middleware.UserID(r.Context())
	result, err := h.Backend.UpdateOwnProfile(r.Context(), userID, changes)
	if err != nil {
		httpresponse.RPCError(w, r, err, http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden,
			http.StatusNotFound, http.StatusConflict, http.StatusUnprocessableEntity)
		return
	}
	writeOwnProfile(w, r, userID, http.StatusOK, result)
}

func writeOwnProfile(w http.ResponseWriter, r *http.Request, userID string, status int, result OwnProfile) {
	if !strings.EqualFold(result.UserID, userID) || (result.State != "INCOMPLETE" && result.State != "COMPLETE") {
		httpresponse.Unavailable(w, r)
		return
	}
	httpresponse.JSON(w, status, result)
}

func readChanges(w http.ResponseWriter, r *http.Request, replace bool) (Changes, bool) {
	var changes Changes
	fields, ok := readJSONFields(w, r, &changes)
	if !ok {
		return Changes{}, false
	}
	if !replace && len(fields) == 0 {
		httpresponse.ValidationError(w, r)
		return Changes{}, false
	}
	invalid := invalidFields(changes, replace)
	for key, value := range fields {
		switch key {
		case "firstName", "lastName", "institute", "course", "academicGroup", "bio", "tagIds", "goalIds", "interestedEventIds":
		default:
			httpresponse.BadRequest(w, r, "Запрос содержит неизвестное поле.")
			return Changes{}, false
		}
		if bytes.Equal(value, []byte("null")) {
			invalid[key] = true
		}
	}
	if len(invalid) != 0 {
		names := make([]string, 0, len(invalid))
		for name := range invalid {
			names = append(names, name)
		}
		sort.Strings(names)
		httpresponse.ValidationError(w, r, names...)
		return Changes{}, false
	}
	return changes, true
}

func invalidFields(changes Changes, replace bool) map[string]bool {
	invalid := make(map[string]bool)
	for _, field := range []struct {
		name     string
		value    *string
		min, max int
		required bool
	}{
		{"firstName", changes.FirstName, 1, 80, replace},
		{"lastName", changes.LastName, 1, 80, replace},
		{"institute", changes.Institute, 1, 120, replace},
		{"academicGroup", changes.AcademicGroup, 1, 32, replace},
		{"bio", changes.Bio, 0, 1000, false},
	} {
		if field.value == nil {
			if field.required {
				invalid[field.name] = true
			}
			continue
		}
		if n := utf8.RuneCountInString(*field.value); n < field.min || n > field.max {
			invalid[field.name] = true
		}
	}
	if changes.Course == nil && replace || changes.Course != nil && (*changes.Course < 1 || *changes.Course > 6) {
		invalid["course"] = true
	}
	for _, field := range []struct {
		name     string
		value    *[]string
		max      int
		required bool
	}{
		{"tagIds", changes.TagIDs, 10, replace},
		{"goalIds", changes.GoalIDs, 3, replace},
		{"interestedEventIds", changes.InterestedEventIDs, 50, false},
	} {
		if !validIDs(field.value, field.max, field.required) {
			invalid[field.name] = true
		}
	}
	return invalid
}

func validIDs(ids *[]string, maximum int, required bool) bool {
	if ids == nil {
		return !required
	}
	if len(*ids) > maximum {
		return false
	}
	seen := make(map[string]bool, len(*ids))
	for _, id := range *ids {
		key := strings.ToLower(id)
		if !httpinput.IsUUID(id) || seen[key] {
			return false
		}
		seen[key] = true
	}
	return true
}
