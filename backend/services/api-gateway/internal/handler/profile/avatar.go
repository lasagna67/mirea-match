package profile

import (
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
)

const (
	maxAvatarSize    = 10 * 1024 * 1024
	maxMultipartSize = maxAvatarSize + 64*1024
)

type AvatarUpload struct {
	Data        []byte
	ContentType string
}

func (h Handler) uploadAvatar(w http.ResponseWriter, r *http.Request) {
	avatar, ok := readAvatar(w, r)
	if !ok {
		return
	}
	if h.Backend == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	avatarURL, err := h.Backend.UploadAvatar(r.Context(), middleware.UserID(r.Context()), avatar)
	if err != nil {
		httpresponse.RPCError(w, r, err, http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden,
			http.StatusNotFound, http.StatusUnprocessableEntity)
		return
	}
	if _, err := url.Parse(avatarURL); avatarURL == "" || err != nil {
		httpresponse.Unavailable(w, r)
		return
	}
	httpresponse.JSON(w, http.StatusOK, struct {
		AvatarURL string `json:"avatarUrl"`
	}{AvatarURL: avatarURL})
}

func readAvatar(w http.ResponseWriter, r *http.Request) (AvatarUpload, bool) {
	mediaType, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "multipart/form-data" || params["boundary"] == "" {
		httpresponse.BadRequest(w, r, "Требуется тело запроса multipart/form-data.")
		return AvatarUpload{}, false
	}
	reader := multipart.NewReader(http.MaxBytesReader(w, r.Body, maxMultipartSize), params["boundary"])
	part, err := reader.NextRawPart()
	if err != nil {
		writeMultipartError(w, r, err)
		return AvatarUpload{}, false
	}
	if part.FormName() != "file" || part.FileName() == "" {
		httpresponse.BadRequest(w, r, "Требуется один файл в поле file.")
		return AvatarUpload{}, false
	}
	data, err := io.ReadAll(io.LimitReader(part, maxAvatarSize+1))
	if err != nil {
		writeMultipartError(w, r, err)
		return AvatarUpload{}, false
	}
	if len(data) == 0 || len(data) > maxAvatarSize {
		httpresponse.ValidationError(w, r, "file")
		return AvatarUpload{}, false
	}
	if _, err := reader.NextRawPart(); err != io.EOF {
		writeMultipartError(w, r, err)
		return AvatarUpload{}, false
	}
	contentType := http.DetectContentType(data)
	switch contentType {
	case "image/jpeg", "image/png", "image/webp":
		return AvatarUpload{Data: data, ContentType: contentType}, true
	default:
		httpresponse.ValidationError(w, r, "file")
		return AvatarUpload{}, false
	}
}

func writeMultipartError(w http.ResponseWriter, r *http.Request, err error) {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		httpresponse.ValidationError(w, r, "file")
		return
	}
	httpresponse.BadRequest(w, r, "Требуется один файл в поле file.")
}

func (h Handler) removeAvatar(w http.ResponseWriter, r *http.Request) {
	if h.Backend == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	if err := h.Backend.RemoveAvatar(r.Context(), middleware.UserID(r.Context())); err != nil {
		httpresponse.RPCError(w, r, err, http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}
