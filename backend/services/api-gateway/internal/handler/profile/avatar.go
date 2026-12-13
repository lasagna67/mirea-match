package profile

import (
	"net/http"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
)

const maxAvatarSize = 10 * 1024 * 1024

func (h Handler) createAvatarUploadURL(w http.ResponseWriter, r *http.Request) {
	size, ok := readMediaSize(w, r, maxAvatarSize)
	if !ok {
		return
	}
	if h.Avatar == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	result, err := h.Avatar.CreateAvatarUploadURL(r.Context(), middleware.UserID(r.Context()), size)
	if err != nil {
		httpresponse.RPCError(w, r, err, http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden,
			http.StatusUnprocessableEntity)
		return
	}
	writeMediaUploadURL(w, r, result)
}

func (h Handler) confirmAvatarUpload(w http.ResponseWriter, r *http.Request) {
	key, ok := readMediaObjectKey(w, r)
	if !ok {
		return
	}
	if h.Avatar == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	if err := h.Avatar.ConfirmAvatarUpload(r.Context(), middleware.UserID(r.Context()), key); err != nil {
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
