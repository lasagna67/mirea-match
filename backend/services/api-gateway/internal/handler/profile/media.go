package profile

import (
	"net/http"
	"net/url"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
)

func readMediaSize(w http.ResponseWriter, r *http.Request, maxSize int64) (int64, bool) {
	var request struct {
		SizeBytes int64 `json:"sizeBytes"`
	}
	fields, ok := readJSONFields(w, r, &request)
	if !ok {
		return 0, false
	}
	delete(fields, "sizeBytes")
	if len(fields) != 0 {
		httpresponse.BadRequest(w, r, "Запрос содержит неизвестное поле.")
		return 0, false
	}
	if request.SizeBytes < 1 || request.SizeBytes > maxSize {
		httpresponse.ValidationError(w, r, "sizeBytes")
		return 0, false
	}
	return request.SizeBytes, true
}

func readMediaObjectKey(w http.ResponseWriter, r *http.Request) (string, bool) {
	var request struct {
		ObjectKey string `json:"objectKey"`
	}
	fields, ok := readJSONFields(w, r, &request)
	if !ok {
		return "", false
	}
	delete(fields, "objectKey")
	if len(fields) != 0 {
		httpresponse.BadRequest(w, r, "Запрос содержит неизвестное поле.")
		return "", false
	}
	if request.ObjectKey == "" {
		httpresponse.ValidationError(w, r, "objectKey")
		return "", false
	}
	return request.ObjectKey, true
}

func writeMediaUploadURL(w http.ResponseWriter, r *http.Request, result AvatarUploadURL) {
	uploadURL, err := url.Parse(result.UploadURL)
	if err != nil || uploadURL.Hostname() == "" || (uploadURL.Scheme != "http" && uploadURL.Scheme != "https") || result.ObjectKey == "" {
		httpresponse.Unavailable(w, r)
		return
	}
	httpresponse.JSON(w, http.StatusOK, result)
}
