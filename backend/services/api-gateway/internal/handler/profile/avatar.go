package profile

import (
	"net/http"
	"net/url"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
)

const maxAvatarSize = 10 * 1024 * 1024

type AvatarUploadURL struct {
	UploadURL string `json:"uploadUrl"`
	ObjectKey string `json:"objectKey"`
}

func (h Handler) createAvatarUploadURL(w http.ResponseWriter, r *http.Request) {
	var request struct {
		SizeBytes int64 `json:"sizeBytes"`
	}
	fields, ok := readJSONFields(w, r, &request)
	if !ok {
		return
	}
	delete(fields, "sizeBytes")
	if len(fields) != 0 {
		httpresponse.BadRequest(w, r, "Запрос содержит неизвестное поле.")
		return
	}
	if request.SizeBytes < 1 || request.SizeBytes > maxAvatarSize {
		httpresponse.ValidationError(w, r, "sizeBytes")
		return
	}
	if h.Avatar == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	result, err := h.Avatar.CreateAvatarUploadURL(r.Context(), middleware.UserID(r.Context()), request.SizeBytes)
	if err != nil {
		httpresponse.RPCError(w, r, err, http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden,
			http.StatusUnprocessableEntity)
		return
	}
	uploadURL, err := url.Parse(result.UploadURL)
	if err != nil || uploadURL.Hostname() == "" || (uploadURL.Scheme != "http" && uploadURL.Scheme != "https") || result.ObjectKey == "" {
		httpresponse.Unavailable(w, r)
		return
	}
	httpresponse.JSON(w, http.StatusOK, result)
}

func (h Handler) confirmAvatarUpload(w http.ResponseWriter, r *http.Request) {
	var request struct {
		ObjectKey string `json:"objectKey"`
	}
	fields, ok := readJSONFields(w, r, &request)
	if !ok {
		return
	}
	delete(fields, "objectKey")
	if len(fields) != 0 {
		httpresponse.BadRequest(w, r, "Запрос содержит неизвестное поле.")
		return
	}
	if request.ObjectKey == "" {
		httpresponse.ValidationError(w, r, "objectKey")
		return
	}
	if h.Avatar == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	if err := h.Avatar.ConfirmAvatarUpload(r.Context(), middleware.UserID(r.Context()), request.ObjectKey); err != nil {
		httpresponse.RPCError(w, r, err, http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden,
			http.StatusNotFound, http.StatusUnprocessableEntity)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

func (h Handler) removeAvatar(w http.ResponseWriter, r *http.Request) {
	if h.Avatar == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	if err := h.Avatar.RemoveAvatar(r.Context(), middleware.UserID(r.Context())); err != nil {
		httpresponse.RPCError(w, r, err, http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}
