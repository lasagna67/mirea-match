package profile

import (
	"encoding/json"
	"io"
	"mime"
	"net/http"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
)

const maxProfileBody = 32 * 1024

func readJSONFields(w http.ResponseWriter, r *http.Request, dst any) (map[string]json.RawMessage, bool) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		httpresponse.BadRequest(w, r, "Требуется тело запроса application/json.")
		return nil, false
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxProfileBody))
	var raw json.RawMessage
	if err := decoder.Decode(&raw); err != nil || decoder.Decode(new(any)) != io.EOF {
		httpresponse.BadRequest(w, r, "Некорректное тело запроса.")
		return nil, false
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil || fields == nil {
		httpresponse.BadRequest(w, r, "Тело запроса должно быть JSON-объектом.")
		return nil, false
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		httpresponse.BadRequest(w, r, "Неверный тип значения.")
		return nil, false
	}
	return fields, true
}
