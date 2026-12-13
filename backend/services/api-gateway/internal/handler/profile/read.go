package profile

import (
	"net/http"
	"strings"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
)

func (h Handler) getOwn(w http.ResponseWriter, r *http.Request) {
	if h.Profile == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	userID := middleware.UserID(r.Context())
	result, err := h.Profile.GetOwnProfile(r.Context(), userID)
	if err != nil {
		httpresponse.RPCError(w, r, err, http.StatusUnauthorized)
		return
	}
	writeOwnProfile(w, r, userID, http.StatusOK, result)
}

func (h Handler) getPublic(w http.ResponseWriter, r *http.Request) {
	profileUserID := r.PathValue("userId")
	if !httpinput.IsUUID(profileUserID) {
		httpresponse.NotFound(w, r)
		return
	}
	if h.Profile == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	result, err := h.Profile.GetPublicProfile(r.Context(), middleware.UserID(r.Context()), profileUserID)
	if err != nil {
		httpresponse.RPCError(w, r, err, http.StatusUnauthorized, http.StatusNotFound)
		return
	}
	if !strings.EqualFold(result.UserID, profileUserID) || result.DisplayName == "" {
		httpresponse.Unavailable(w, r)
		return
	}
	if result.Tags == nil {
		result.Tags = []CatalogTerm{}
	}
	if result.Goals == nil {
		result.Goals = []CatalogTerm{}
	}
	if result.Photos == nil {
		result.Photos = []Photo{}
	}
	httpresponse.JSON(w, http.StatusOK, result)
}
