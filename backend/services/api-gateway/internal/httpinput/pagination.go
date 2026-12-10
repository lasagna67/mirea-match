package httpinput

import (
	"errors"
	"net/url"
	"strconv"
	"unicode/utf8"
)

type Pagination struct {
	Cursor string
	Limit  int
}

func ParsePagination(values url.Values) (Pagination, error) {
	cursor, err := ParseCursor(values, "cursor")
	if err != nil {
		return Pagination{}, err
	}
	limit, err := ParseLimit(values)
	return Pagination{Cursor: cursor, Limit: limit}, err
}

func ParseCursor(values url.Values, name string) (string, error) {
	cursor, exists := values[name]
	if !exists {
		return "", nil
	}
	if len(cursor) != 1 || cursor[0] == "" || !utf8.ValidString(cursor[0]) || utf8.RuneCountInString(cursor[0]) > 2048 {
		return "", errors.New("Параметр " + name + " должен содержать один непустой курсор длиной до 2048 символов.")
	}
	return cursor[0], nil
}

func ParseLimit(values url.Values) (int, error) {
	limits, exists := values["limit"]
	if !exists {
		return 20, nil
	}
	if len(limits) != 1 {
		return 0, errors.New("Параметр limit должен иметь одно значение.")
	}
	limit, err := strconv.Atoi(limits[0])
	if err != nil || limit < 1 || limit > 100 {
		return 0, errors.New("limit должен быть целым числом от 1 до 100.")
	}
	return limit, nil
}
