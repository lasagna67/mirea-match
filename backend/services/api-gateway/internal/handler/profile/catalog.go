package profile

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
)

func (h Handler) listCatalog(kind CatalogKind) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query, err := readCatalogQuery(r.URL.RawQuery, kind)
		if err != nil {
			httpresponse.BadRequest(w, r, err.Error())
			return
		}
		if h.Catalog == nil {
			httpresponse.Unavailable(w, r)
			return
		}
		userID := middleware.UserID(r.Context())
		if kind == CatalogTags && query.EventID != "" && !h.catalogEventAvailable(w, r, userID, query.EventID) {
			return
		}
		page, err := h.Catalog.ListCatalog(r.Context(), userID, kind, query)
		if err != nil {
			httpresponse.RPCError(w, r, err, http.StatusBadRequest, http.StatusUnauthorized, http.StatusNotFound)
			return
		}
		if page.Items == nil {
			page.Items = []CatalogTerm{}
		}
		httpresponse.JSON(w, http.StatusOK, page)
	}
}

func (h Handler) createCatalogTerm(kind CatalogKind) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		input, ok := readCatalogTerm(w, r, kind)
		if !ok {
			return
		}
		if h.Catalog == nil {
			httpresponse.Unavailable(w, r)
			return
		}
		userID := middleware.UserID(r.Context())
		if input.EventID != nil && !h.catalogEventAvailable(w, r, userID, *input.EventID) {
			return
		}
		term, created, err := h.Catalog.CreateCatalogTerm(r.Context(), userID, kind, input)
		if err != nil {
			httpresponse.RPCError(w, r, err, http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden,
				http.StatusNotFound, http.StatusUnprocessableEntity, http.StatusTooManyRequests)
			return
		}
		status := http.StatusOK
		if created {
			status = http.StatusCreated
		}
		httpresponse.JSON(w, status, term)
	}
}

func (h Handler) catalogEventAvailable(w http.ResponseWriter, r *http.Request, userID, eventID string) bool {
	if h.CheckCatalogEvent == nil {
		httpresponse.Unavailable(w, r)
		return false
	}
	if err := h.CheckCatalogEvent(r.Context(), userID, eventID); err != nil {
		httpresponse.RPCError(w, r, err, http.StatusNotFound, http.StatusForbidden)
		return false
	}
	return true
}

func readCatalogQuery(raw string, kind CatalogKind) (CatalogQuery, error) {
	values, err := url.ParseQuery(raw)
	if err != nil {
		return CatalogQuery{}, errors.New("Некорректная строка запроса.")
	}
	for _, name := range []string{"q", "eventId", "cursor", "limit", "type"} {
		if value, ok := values[name]; ok && (len(value) != 1 || value[0] == "") {
			return CatalogQuery{}, errors.New("Параметр " + name + " должен иметь одно непустое значение.")
		}
	}
	query := CatalogQuery{
		Query:   values.Get("q"),
		EventID: values.Get("eventId"),
		Cursor:  values.Get("cursor"),
		Limit:   20,
		Type:    values.Get("type"),
	}
	if query.Type != "" && (kind != CatalogTags || !utf8.ValidString(query.Type)) {
		return CatalogQuery{}, errors.New("Некорректный параметр type.")
	}
	if !utf8.ValidString(query.Query) || utf8.RuneCountInString(query.Query) > 80 {
		return CatalogQuery{}, errors.New("q должен содержать не больше 80 символов UTF-8.")
	}
	if query.EventID != "" {
		if kind == CatalogGoals {
			return CatalogQuery{}, errors.New("Параметр eventId недоступен для целей.")
		}
		if !httpinput.IsUUID(query.EventID) {
			return CatalogQuery{}, errors.New("eventId должен быть UUID.")
		}
	}
	if !utf8.ValidString(query.Cursor) || utf8.RuneCountInString(query.Cursor) > 2048 {
		return CatalogQuery{}, errors.New("Курсор должен содержать не больше 2048 символов UTF-8.")
	}
	if limit := values.Get("limit"); limit != "" {
		query.Limit, err = strconv.Atoi(limit)
		if err != nil || query.Limit < 1 || query.Limit > 100 {
			return CatalogQuery{}, errors.New("limit должен быть целым числом от 1 до 100.")
		}
	}
	return query, nil
}

func readCatalogTerm(w http.ResponseWriter, r *http.Request, kind CatalogKind) (CatalogTermInput, bool) {
	var term CatalogTermInput
	fields, ok := readJSONFields(w, r, &term)
	if !ok {
		return CatalogTermInput{}, false
	}
	for name := range fields {
		switch name {
		case "title", "scope", "eventId":
		case "type":
			if kind == CatalogGoals {
				httpresponse.BadRequest(w, r, "Цели не имеют типа.")
				return CatalogTermInput{}, false
			}
		default:
			httpresponse.BadRequest(w, r, "Запрос содержит неизвестное поле.")
			return CatalogTermInput{}, false
		}
	}
	var invalid []string
	term.Title = strings.TrimSpace(term.Title)
	if n := utf8.RuneCountInString(term.Title); n < 1 || n > 80 {
		invalid = append(invalid, "title")
	}
	if kind == CatalogTags && (term.Type == nil || (*term.Type != "INTEREST" && *term.Type != "SKILL")) {
		invalid = append(invalid, "type")
	}
	_, hasEventID := fields["eventId"]
	switch {
	case term.Scope == "GLOBAL":
		if hasEventID {
			invalid = append(invalid, "eventId")
		}
	case term.Scope == "EVENT" && kind == CatalogTags:
		if term.EventID == nil || !httpinput.IsUUID(*term.EventID) {
			invalid = append(invalid, "eventId")
		}
	default:
		invalid = append(invalid, "scope")
		if kind == CatalogGoals && hasEventID {
			invalid = append(invalid, "eventId")
		}
	}
	if len(invalid) != 0 {
		httpresponse.ValidationError(w, r, invalid...)
		return CatalogTermInput{}, false
	}
	return term, true
}
