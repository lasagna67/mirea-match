package profile

import (
	"net/http"
	"strconv"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
)

const maxPhotoPosition = 3

func (h Handler) createPhotoUploadURL(w http.ResponseWriter, r *http.Request) {
	var request struct {
		SizeBytes int64 `json:"sizeBytes"`
		Position  int   `json:"position"`
	}
	fields, ok := readJSONFields(w, r, &request)
	if !ok {
		return
	}
	delete(fields, "sizeBytes")
	delete(fields, "position")
	if len(fields) != 0 {
		httpresponse.BadRequest(w, r, "Запрос содержит неизвестное поле.")
		return
	}
	var invalid []string
	if request.Position < 1 || request.Position > maxPhotoPosition {
		invalid = append(invalid, "position")
	}
	if request.SizeBytes < 1 || request.SizeBytes > maxAvatarSize {
		invalid = append(invalid, "sizeBytes")
	}
	if len(invalid) != 0 {
		httpresponse.ValidationError(w, r, invalid...)
		return
	}
	if h.Photos == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	result, err := h.Photos.CreatePhotoUploadURL(r.Context(), middleware.UserID(r.Context()), request.Position, request.SizeBytes)
	if err != nil {
		photoRPCError(w, r, err)
		return
	}
	writeMediaUploadURL(w, r, result)
}

func (h Handler) confirmPhotoUpload(w http.ResponseWriter, r *http.Request) {
	position, ok := readPhotoPosition(w, r)
	if !ok {
		return
	}
	key, ok := readMediaObjectKey(w, r)
	if !ok {
		return
	}
	if h.Photos == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	if err := h.Photos.ConfirmPhotoUpload(r.Context(), middleware.UserID(r.Context()), position, key); err != nil {
		photoRPCError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

func (h Handler) removePhoto(w http.ResponseWriter, r *http.Request) {
	position, ok := readPhotoPosition(w, r)
	if !ok {
		return
	}
	if h.Photos == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	if err := h.Photos.RemovePhoto(r.Context(), middleware.UserID(r.Context()), position); err != nil {
		photoRPCError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

func readPhotoPosition(w http.ResponseWriter, r *http.Request) (int, bool) {
	position, err := strconv.Atoi(r.PathValue("position"))
	if err != nil || position < 1 || position > maxPhotoPosition {
		httpresponse.BadRequest(w, r, "Позиция фото должна быть целым числом от 1 до 3.")
		return 0, false
	}
	return position, true
}

func photoRPCError(w http.ResponseWriter, r *http.Request, err error) {
	httpresponse.RPCError(w, r, err, http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden,
		http.StatusNotFound, http.StatusConflict, http.StatusUnprocessableEntity)
}
