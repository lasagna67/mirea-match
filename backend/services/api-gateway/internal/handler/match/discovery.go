package match

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpdto"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
)

type DiscoveryQuery struct {
	Mode       string
	Institutes []string
	Courses    []int
	TagIDs     []string
	GoalIDs    []string
	EventID    string
	Pagination Pagination
}

type DiscoveryPage struct {
	Items      []ProfileCard `json:"items"`
	NextCursor *string       `json:"nextCursor"`
}

type ProfileCard struct {
	UserPreview
	Institute     string                `json:"institute,omitempty"`
	Course        int                   `json:"course,omitempty"`
	Bio           *string               `json:"bio,omitempty"`
	Tags          []httpdto.CatalogTerm `json:"tags"`
	Goals         []httpdto.CatalogTerm `json:"goals"`
	SharedTagIDs  []string              `json:"sharedTagIds,omitempty"`
	SharedGoalIDs []string              `json:"sharedGoalIds,omitempty"`
}

func (h Handler) listDiscovery(w http.ResponseWriter, r *http.Request) {
	query, err := readDiscoveryQuery(r.URL.RawQuery)
	if err != nil {
		httpresponse.BadRequest(w, r, err.Error())
		return
	}
	if h.Backend == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	page, err := h.Backend.ListDiscovery(r.Context(), middleware.UserID(r.Context()), query)
	if err != nil {
		httpresponse.RPCError(w, r, err, http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusUnprocessableEntity)
		return
	}
	items := make([]ProfileCard, 0, len(page.Items))
	for _, item := range page.Items {
		if item.Tags == nil {
			item.Tags = []httpdto.CatalogTerm{}
		}
		if item.Goals == nil {
			item.Goals = []httpdto.CatalogTerm{}
		}
		items = append(items, item)
	}
	page.Items = items
	httpresponse.JSON(w, http.StatusOK, page)
}

func readDiscoveryQuery(raw string) (DiscoveryQuery, error) {
	values, err := url.ParseQuery(raw)
	if err != nil {
		return DiscoveryQuery{}, errors.New("Некорректная строка запроса.")
	}
	pagination, err := httpinput.ParsePagination(values)
	if err != nil {
		return DiscoveryQuery{}, err
	}
	for _, name := range []string{"mode", "eventId"} {
		if entries, ok := values[name]; ok && (len(entries) != 1 || entries[0] == "") {
			return DiscoveryQuery{}, errors.New("Параметр " + name + " должен иметь одно непустое значение.")
		}
	}
	query := DiscoveryQuery{
		Mode:       values.Get("mode"),
		Institutes: values["institute"],
		TagIDs:     values["tagId"],
		GoalIDs:    values["goalId"],
		EventID:    values.Get("eventId"),
		Pagination: pagination,
	}
	switch query.Mode {
	case "", "FRIENDS", "TEAM", "EVENTS":
	default:
		return DiscoveryQuery{}, errors.New("Допустимые значения mode: FRIENDS, TEAM и EVENTS.")
	}
	if query.EventID != "" && !httpinput.IsUUID(query.EventID) {
		return DiscoveryQuery{}, errors.New("eventId должен быть UUID.")
	}
	if !validInstitutes(query.Institutes) {
		return DiscoveryQuery{}, errors.New("institute принимает до 20 уникальных названий длиной от 1 до 120 символов.")
	}
	if !validDiscoveryIDs(query.TagIDs) || !validDiscoveryIDs(query.GoalIDs) {
		return DiscoveryQuery{}, errors.New("tagId и goalId принимают до 20 уникальных UUID каждый.")
	}
	courses, err := parseCourses(values["course"])
	if err != nil {
		return DiscoveryQuery{}, err
	}
	query.Courses = courses
	return query, nil
}

func validInstitutes(institutes []string) bool {
	if len(institutes) > 20 {
		return false
	}
	seen := make(map[string]bool, len(institutes))
	for _, name := range institutes {
		if name == "" || !utf8.ValidString(name) || utf8.RuneCountInString(name) > 120 || seen[name] {
			return false
		}
		seen[name] = true
	}
	return true
}

func validDiscoveryIDs(ids []string) bool {
	if len(ids) > 20 {
		return false
	}
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		key := strings.ToLower(id)
		if !httpinput.IsUUID(id) || seen[key] {
			return false
		}
		seen[key] = true
	}
	return true
}

func parseCourses(values []string) ([]int, error) {
	var courses []int
	var seen [7]bool
	for _, value := range values {
		course, err := strconv.Atoi(value)
		if err != nil || course < 1 || course > 6 || seen[course] {
			return nil, errors.New("course принимает уникальные целые числа от 1 до 6.")
		}
		seen[course] = true
		courses = append(courses, course)
	}
	return courses, nil
}
