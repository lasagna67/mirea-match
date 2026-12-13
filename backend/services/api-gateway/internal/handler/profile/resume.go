package profile

import (
	"net/http"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
)

const maxResumeSize = 10 * 1024 * 1024

func (h Handler) createResumeUploadURL(w http.ResponseWriter, r *http.Request) {
	size, ok := readMediaSize(w, r, maxResumeSize)
	if !ok {
		return
	}
	if h.Resume == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	result, err := h.Resume.CreateResumeUploadURL(r.Context(), middleware.UserID(r.Context()), size)
	if err != nil {
		resumeRPCError(w, r, err)
		return
	}
	writeMediaUploadURL(w, r, result)
}

func (h Handler) confirmResumeUpload(w http.ResponseWriter, r *http.Request) {
	key, ok := readMediaObjectKey(w, r)
	if !ok {
		return
	}
	if h.Resume == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	if err := h.Resume.ConfirmResumeUpload(r.Context(), middleware.UserID(r.Context()), key); err != nil {
		resumeRPCError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

func (h Handler) removeResume(w http.ResponseWriter, r *http.Request) {
	if h.Resume == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	if err := h.Resume.RemoveResume(r.Context(), middleware.UserID(r.Context())); err != nil {
		resumeRPCError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

func resumeRPCError(w http.ResponseWriter, r *http.Request, err error) {
	httpresponse.RPCError(w, r, err, http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden,
		http.StatusNotFound, http.StatusConflict, http.StatusUnprocessableEntity)
}
