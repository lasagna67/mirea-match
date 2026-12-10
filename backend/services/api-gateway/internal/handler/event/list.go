package event

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
)

type ListHandler struct {
	ListEvents func(ctx context.Context, query ListQuery) (Page, error)
}

type ListQuery struct {
	UserID   string
	Relation string
	TagIDs   []string
	DateFrom string
	DateTo   string
	Cursor   string
	Limit    int
}

type Page struct {
	Items      []Card  `json:"items"`
	NextCursor *string `json:"nextCursor"`
}

type Card struct {
	EventID        string        `json:"eventId"`
	Title          string        `json:"title"`
	Summary        string        `json:"summary,omitempty"`
	Date           string        `json:"date"`
	Organizer      UserPreview   `json:"organizer"`
	MemberCount    int           `json:"memberCount"`
	MemberPreviews []UserPreview `json:"memberPreviews,omitempty"`
	Joined         bool          `json:"joined"`
	Tags           []Tag         `json:"tags,omitempty"`
}

type UserPreview struct {
	UserID             string  `json:"userId"`
	DisplayName        string  `json:"displayName"`
	AvatarURL          *string `json:"avatarUrl"`
	UniversityVerified *bool   `json:"universityVerified,omitempty"`
}

type Tag struct {
	ID      string  `json:"id"`
	Title   string  `json:"title"`
	Scope   string  `json:"scope"`
	EventID *string `json:"eventId,omitempty"`
	Origin  *string `json:"origin,omitempty"`
}

func (h ListHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	query, err := parseEventListQuery(r.URL.RawQuery)
	if err != nil {
		httpresponse.BadRequest(w, r, err.Error())
		return
	}
	if h.ListEvents == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	query.UserID = middleware.UserID(r.Context())
	page, err := h.ListEvents(r.Context(), query)
	if err != nil {
		httpresponse.RPCError(w, r, err, http.StatusBadRequest, http.StatusUnauthorized, http.StatusUnprocessableEntity)
		return
	}
	if page.Items == nil {
		page.Items = []Card{}
	}
	for _, card := range page.Items {
		if !card.valid() {
			httpresponse.Unavailable(w, r)
			return
		}
	}
	httpresponse.JSON(w, http.StatusOK, page)
}

func (c Card) valid() bool {
	if !httpinput.IsUUID(c.EventID) || c.Title == "" || utf8.RuneCountInString(c.Title) > 120 ||
		utf8.RuneCountInString(c.Summary) > 250 || c.MemberCount < 0 || len(c.MemberPreviews) > 5 {
		return false
	}
	if _, err := time.Parse(time.DateOnly, c.Date); err != nil || !c.Organizer.valid() {
		return false
	}
	for _, member := range c.MemberPreviews {
		if !member.valid() {
			return false
		}
	}
	for _, tag := range c.Tags {
		if !tag.valid() {
			return false
		}
	}
	return true
}

func (u UserPreview) valid() bool {
	return httpinput.IsUUID(u.UserID) && u.DisplayName != "" && utf8.RuneCountInString(u.DisplayName) <= 161
}

func (t Tag) valid() bool {
	if !httpinput.IsUUID(t.ID) || t.Title == "" || utf8.RuneCountInString(t.Title) > 80 ||
		t.Origin != nil && *t.Origin != "SYSTEM" && *t.Origin != "USER" {
		return false
	}
	switch t.Scope {
	case "GLOBAL":
		return t.EventID == nil
	case "EVENT":
		return t.EventID != nil && httpinput.IsUUID(*t.EventID)
	default:
		return false
	}
}

func parseEventListQuery(rawQuery string) (ListQuery, error) {
	values, err := url.ParseQuery(rawQuery)
	if err != nil {
		return ListQuery{}, errors.New("Некорректная строка запроса.")
	}
	for _, name := range []string{"relation", "dateFrom", "dateTo", "cursor", "limit"} {
		if value, ok := values[name]; ok && (len(value) != 1 || value[0] == "") {
			return ListQuery{}, errors.New("Параметр " + name + " должен иметь одно непустое значение.")
		}
	}
	query := ListQuery{
		Relation: values.Get("relation"),
		TagIDs:   values["tagId"],
		DateFrom: values.Get("dateFrom"),
		DateTo:   values.Get("dateTo"),
		Cursor:   values.Get("cursor"),
		Limit:    20,
	}
	switch query.Relation {
	case "", "created", "joined":
	default:
		return ListQuery{}, errors.New("Допустимые значения relation: created и joined.")
	}
	for _, date := range []string{query.DateFrom, query.DateTo} {
		if date == "" {
			continue
		}
		if _, err := time.Parse(time.DateOnly, date); err != nil {
			return ListQuery{}, errors.New("Даты должны иметь формат YYYY-MM-DD.")
		}
	}
	if query.DateFrom != "" && query.DateTo != "" && query.DateFrom >= query.DateTo {
		return ListQuery{}, errors.New("dateFrom должен быть раньше dateTo.")
	}
	if !utf8.ValidString(query.Cursor) || utf8.RuneCountInString(query.Cursor) > 2048 {
		return ListQuery{}, errors.New("Курсор должен содержать не больше 2048 символов UTF-8.")
	}
	if limit := values.Get("limit"); limit != "" {
		query.Limit, err = strconv.Atoi(limit)
		if err != nil || query.Limit < 1 || query.Limit > 100 {
			return ListQuery{}, errors.New("limit должен быть целым числом от 1 до 100.")
		}
	}
	if len(query.TagIDs) > 20 {
		return ListQuery{}, errors.New("Допустимо не больше 20 значений tagId.")
	}
	if !validTagIDs(query.TagIDs) {
		return ListQuery{}, errors.New("Каждый tagId должен быть уникальным UUID.")
	}
	return query, nil
}

func validTagIDs(ids []string) bool {
	seen := make(map[string]bool, len(ids))
	for _, tagID := range ids {
		key := strings.ToLower(tagID)
		if !httpinput.IsUUID(tagID) || seen[key] {
			return false
		}
		seen[key] = true
	}
	return true
}
