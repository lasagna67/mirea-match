package profile

import (
	"context"
	"net/http"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
)

type ProfileBackend interface {
	GetOwnProfile(ctx context.Context, userID string) (OwnProfile, error)
	GetPublicProfile(ctx context.Context, viewerID, profileUserID string) (PublicProfile, error)
	ReplaceOwnProfile(ctx context.Context, userID string, changes Changes) (result OwnProfile, created bool, err error)
	UpdateOwnProfile(ctx context.Context, userID string, changes Changes) (OwnProfile, error)
	UpdatePrivacy(ctx context.Context, userID string, changes PrivacyChanges) (Privacy, error)
}

type AvatarBackend interface {
	CreateAvatarUploadURL(ctx context.Context, userID string, sizeBytes int64) (AvatarUploadURL, error)
	ConfirmAvatarUpload(ctx context.Context, userID, objectKey string) error
	RemoveAvatar(ctx context.Context, userID string) error
}

type CatalogBackend interface {
	ListCatalog(ctx context.Context, userID string, kind CatalogKind, query CatalogQuery) (CatalogPage, error)
	CreateCatalogTerm(ctx context.Context, userID string, kind CatalogKind, term CatalogTermInput) (result CatalogTerm, created bool, err error)
}

type Handler struct {
	Profile           ProfileBackend
	Catalog           CatalogBackend
	Avatar            AvatarBackend
	CheckCatalogEvent func(ctx context.Context, userID, eventID string) error
}

func (h Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/me/profile", h.getOwn)
	mux.HandleFunc("PUT /api/v1/me/profile", middleware.RequireCSRF(h.replaceOwn))
	mux.HandleFunc("PATCH /api/v1/me/profile", middleware.RequireCSRF(h.updateOwn))
	mux.HandleFunc("PATCH /api/v1/me/profile/privacy", middleware.RequireCSRF(h.updatePrivacy))
	mux.HandleFunc("POST /api/v1/me/profile/avatar/upload-url", middleware.RequireCSRF(h.createAvatarUploadURL))
	mux.HandleFunc("PUT /api/v1/me/profile/avatar", middleware.RequireCSRF(h.confirmAvatarUpload))
	mux.HandleFunc("DELETE /api/v1/me/profile/avatar", middleware.RequireCSRF(h.removeAvatar))
	mux.HandleFunc("GET /api/v1/profiles/{userId}", h.getPublic)
	mux.HandleFunc("GET /api/v1/tags", h.listCatalog(CatalogTags))
	mux.HandleFunc("POST /api/v1/tags", middleware.RequireAdmin(middleware.RequireCSRF(h.createCatalogTerm(CatalogTags))))
	mux.HandleFunc("GET /api/v1/goals", h.listCatalog(CatalogGoals))
	mux.HandleFunc("POST /api/v1/goals", middleware.RequireAdmin(middleware.RequireCSRF(h.createCatalogTerm(CatalogGoals))))
}
