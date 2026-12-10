package profile

import (
	"encoding/json"
	"net/http"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
)

const maxProfileBody = 32 * 1024

func readJSONFields(w http.ResponseWriter, r *http.Request, dst any) (map[string]json.RawMessage, bool) {
	fields, err := httpinput.DecodeObject(w, r, maxProfileBody, dst)
	if err != nil {
		httpresponse.BadRequest(w, r, err.Error())
		return nil, false
	}
	return fields, true
}
