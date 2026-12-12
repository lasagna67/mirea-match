package httpinput

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"unicode/utf8"
)

// DecodeObject reads one JSON object. The field map preserves property presence
// so the caller can check the operation's allowed and required fields.
func DecodeObject(w http.ResponseWriter, r *http.Request, maxBytes int64, dst any) (map[string]json.RawMessage, error) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		return nil, errors.New("Требуется тело запроса application/json.")
	}
	return DecodeJSONObject(http.MaxBytesReader(w, r.Body, maxBytes), dst)
}

// DecodeJSONObject reads one object without merging duplicate property names.
// A nil dst requests only the original property values.
func DecodeJSONObject(body io.Reader, dst any) (map[string]json.RawMessage, error) {
	decoder := json.NewDecoder(body)
	var raw json.RawMessage
	if err := decoder.Decode(&raw); err != nil || decoder.Decode(new(any)) != io.EOF || !utf8.Valid(raw) {
		return nil, errors.New("Некорректное тело запроса.")
	}
	if raw[0] != '{' {
		return nil, errors.New("Тело запроса должно быть JSON-объектом.")
	}
	object := json.NewDecoder(bytes.NewReader(raw))
	// raw is already syntactically valid. Read keys before Go can merge duplicates.
	_, _ = object.Token()
	fields := make(map[string]json.RawMessage)
	for object.More() {
		key, _ := object.Token()
		name := key.(string)
		if _, exists := fields[name]; exists {
			return nil, errors.New("Запрос содержит повторяющееся поле.")
		}
		var value json.RawMessage
		if err := object.Decode(&value); err != nil {
			return nil, errors.New("Некорректное тело запроса.")
		}
		fields[name] = value
	}
	if dst != nil {
		if err := json.Unmarshal(raw, dst); err != nil {
			return nil, errors.New("Неверный тип значения.")
		}
	}
	return fields, nil
}
