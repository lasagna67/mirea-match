package profile

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"unicode/utf8"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
)

type CatalogKind string

type CatalogBackend interface {
	ListCatalog(ctx context.Context, userID string, kind CatalogKind, query CatalogQuery) (CatalogPage, error)
	CreateCatalogTerm(ctx context.Context, userID string, kind CatalogKind, term CatalogTermInput) (result CatalogTerm, created bool, err error)
}

const (
	CatalogTags  CatalogKind = "tags"
	CatalogGoals CatalogKind = "goals"
)

type CatalogQuery struct {
	Query   string
	EventID string
	Cursor  string
	Limit   int
}

type CatalogPage struct {
	Items      []CatalogTerm `json:"items"`
	NextCursor *string       `json:"nextCursor"`
}

type CatalogTermInput struct {
	Title   string  `json:"title"`
	Scope   string  `json:"scope"`
	EventID *string `json:"eventId"`
}

func (h Handler) listCatalog(kind CatalogKind) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query, err := readCatalogQuery(r.URL.RawQuery)
		if err != nil {
			httpresponse.BadRequest(w, r, err.Error())
			return
		}
		if h.Catalog == nil {
			httpresponse.Unavailable(w, r)
			return
		}
		page, err := h.Catalog.ListCatalog(r.Context(), middleware.UserID(r.Context()), kind, query)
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
		input, ok := readCatalogTerm(w, r)
		if !ok {
			return
		}
		if h.Catalog == nil {
			httpresponse.Unavailable(w, r)
			return
		}
		term, created, err := h.Catalog.CreateCatalogTerm(r.Context(), middleware.UserID(r.Context()), kind, input)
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

func readCatalogQuery(raw string) (CatalogQuery, error) {
	values, err := url.ParseQuery(raw)
	if err != nil {
		return CatalogQuery{}, errors.New("Некорректная строка запроса.")
	}
	for _, name := range []string{"q", "eventId", "cursor", "limit"} {
		if value, ok := values[name]; ok && (len(value) != 1 || value[0] == "") {
			return CatalogQuery{}, errors.New("Параметр " + name + " должен иметь одно непустое значение.")
		}
	}
	query := CatalogQuery{
		Query:   values.Get("q"),
		EventID: values.Get("eventId"),
		Cursor:  values.Get("cursor"),
		Limit:   20,
	}
	if !utf8.ValidString(query.Query) || utf8.RuneCountInString(query.Query) > 80 {
		return CatalogQuery{}, errors.New("q должен содержать не больше 80 символов UTF-8.")
	}
	if query.EventID != "" && !httpinput.IsUUID(query.EventID) {
		return CatalogQuery{}, errors.New("eventId должен быть UUID.")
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

func readCatalogTerm(w http.ResponseWriter, r *http.Request) (CatalogTermInput, bool) {
	var term CatalogTermInput
	fields, ok := readJSONFields(w, r, &term)
	if !ok {
		return CatalogTermInput{}, false
	}
	for name := range fields {
		switch name {
		case "title", "scope", "eventId":
		default:
			httpresponse.BadRequest(w, r, "Запрос содержит неизвестное поле.")
			return CatalogTermInput{}, false
		}
	}
	var invalid []string
	if n := utf8.RuneCountInString(term.Title); n < 1 || n > 80 {
		invalid = append(invalid, "title")
	}
	switch term.Scope {
	case "GLOBAL":
		if _, ok := fields["eventId"]; ok {
			invalid = append(invalid, "eventId")
		}
	case "EVENT":
		if term.EventID == nil || !httpinput.IsUUID(*term.EventID) {
			invalid = append(invalid, "eventId")
		}
	default:
		invalid = append(invalid, "scope")
	}
	if len(invalid) != 0 {
		httpresponse.ValidationError(w, r, invalid...)
		return CatalogTermInput{}, false
	}
	return term, true
}
