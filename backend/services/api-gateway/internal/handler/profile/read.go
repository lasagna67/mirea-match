package profile

import (
	"context"
	"net/http"
	"strings"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
)

// Backend supplies the private and public projections separately. Profile
// applies its visibility rules using the verified viewer ID.
type Backend interface {
	GetOwnProfile(ctx context.Context, userID string) (OwnProfile, error)
	GetPublicProfile(ctx context.Context, viewerID, profileUserID string) (PublicProfile, error)
	ReplaceOwnProfile(ctx context.Context, userID string, changes Changes) (result OwnProfile, created bool, err error)
	UpdateOwnProfile(ctx context.Context, userID string, changes Changes) (OwnProfile, error)
	UpdatePrivacy(ctx context.Context, userID string, changes PrivacyChanges) (Privacy, error)
	UploadAvatar(ctx context.Context, userID string, avatar AvatarUpload) (string, error)
	RemoveAvatar(ctx context.Context, userID string) error
	ListCatalog(ctx context.Context, userID string, kind CatalogKind, query CatalogQuery) (CatalogPage, error)
	CreateCatalogTerm(ctx context.Context, userID string, kind CatalogKind, term CatalogTermInput) (result CatalogTerm, created bool, err error)
}

type Handler struct {
	Backend Backend
}

func (h Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/me/profile", h.getOwn)
	mux.HandleFunc("PUT /api/v1/me/profile", middleware.RequireCSRF(h.replaceOwn))
	mux.HandleFunc("PATCH /api/v1/me/profile", middleware.RequireCSRF(h.updateOwn))
	mux.HandleFunc("PATCH /api/v1/me/profile/privacy", middleware.RequireCSRF(h.updatePrivacy))
	mux.HandleFunc("PUT /api/v1/me/profile/avatar", middleware.RequireCSRF(h.uploadAvatar))
	mux.HandleFunc("DELETE /api/v1/me/profile/avatar", middleware.RequireCSRF(h.removeAvatar))
	mux.HandleFunc("GET /api/v1/profiles/{userId}", h.getPublic)
	mux.HandleFunc("GET /api/v1/tags", h.listCatalog(CatalogTags))
	mux.HandleFunc("POST /api/v1/tags", middleware.RequireCSRF(h.createCatalogTerm(CatalogTags)))
	mux.HandleFunc("GET /api/v1/goals", h.listCatalog(CatalogGoals))
	mux.HandleFunc("POST /api/v1/goals", middleware.RequireCSRF(h.createCatalogTerm(CatalogGoals)))
}

func (h Handler) getOwn(w http.ResponseWriter, r *http.Request) {
	if h.Backend == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	userID := middleware.UserID(r.Context())
	result, err := h.Backend.GetOwnProfile(r.Context(), userID)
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
	if h.Backend == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	result, err := h.Backend.GetPublicProfile(r.Context(), middleware.UserID(r.Context()), profileUserID)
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
	httpresponse.JSON(w, http.StatusOK, result)
}
