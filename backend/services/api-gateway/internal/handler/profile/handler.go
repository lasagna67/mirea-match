package profile

import (
	"context"
	"net/http"
	"time"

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

type ResumeBackend interface {
	CreateResumeUploadURL(ctx context.Context, userID string, sizeBytes int64) (AvatarUploadURL, error)
	ConfirmResumeUpload(ctx context.Context, userID, objectKey string) error
	RemoveResume(ctx context.Context, userID string) error
}

type PhotoBackend interface {
	CreatePhotoUploadURL(ctx context.Context, userID string, position int, sizeBytes int64) (AvatarUploadURL, error)
	ConfirmPhotoUpload(ctx context.Context, userID string, position int, objectKey string) error
	RemovePhoto(ctx context.Context, userID string, position int) error
}

type CatalogBackend interface {
	ListCatalog(ctx context.Context, userID string, kind CatalogKind, query CatalogQuery) (CatalogPage, error)
	CreateCatalogTerm(ctx context.Context, userID string, kind CatalogKind, term CatalogTermInput) (result CatalogTerm, created bool, err error)
}

type Handler struct {
	Profile           ProfileBackend
	Catalog           CatalogBackend
	Avatar            AvatarBackend
	Resume            ResumeBackend
	Photos            PhotoBackend
	CheckCatalogEvent func(ctx context.Context, userID, eventID string) error
}

func (h Handler) RegisterRoutes(mux *http.ServeMux) {
	catalogWrites := catalogWriteLimiter{requests: make(map[string][]time.Time)}
	mux.HandleFunc("GET /api/v1/me/profile", h.getOwn)
	mux.HandleFunc("PUT /api/v1/me/profile", middleware.RequireCSRF(h.replaceOwn))
	mux.HandleFunc("PATCH /api/v1/me/profile", middleware.RequireCSRF(h.updateOwn))
	mux.HandleFunc("PATCH /api/v1/me/profile/privacy", middleware.RequireCSRF(h.updatePrivacy))
	mux.HandleFunc("POST /api/v1/me/profile/avatar/upload-url", middleware.RequireCSRF(h.createAvatarUploadURL))
	mux.HandleFunc("PUT /api/v1/me/profile/avatar", middleware.RequireCSRF(h.confirmAvatarUpload))
	mux.HandleFunc("DELETE /api/v1/me/profile/avatar", middleware.RequireCSRF(h.removeAvatar))
	mux.HandleFunc("POST /api/v1/me/profile/photos/upload-url", middleware.RequireCSRF(h.createPhotoUploadURL))
	mux.HandleFunc("PUT /api/v1/me/profile/photos/{position}", middleware.RequireCSRF(h.confirmPhotoUpload))
	mux.HandleFunc("DELETE /api/v1/me/profile/photos/{position}", middleware.RequireCSRF(h.removePhoto))
	mux.HandleFunc("POST /api/v1/me/profile/resume/upload-url", middleware.RequireCSRF(h.createResumeUploadURL))
	mux.HandleFunc("PUT /api/v1/me/profile/resume", middleware.RequireCSRF(h.confirmResumeUpload))
	mux.HandleFunc("DELETE /api/v1/me/profile/resume", middleware.RequireCSRF(h.removeResume))
	mux.HandleFunc("GET /api/v1/profiles/{userId}", h.getPublic)
	mux.HandleFunc("GET /api/v1/tags", h.listCatalog(CatalogTags))
	mux.HandleFunc("POST /api/v1/tags", middleware.RequireAdmin(middleware.RequireCSRF(catalogWrites.wrap(h.createCatalogTerm(CatalogTags)))))
	mux.HandleFunc("GET /api/v1/goals", h.listCatalog(CatalogGoals))
	mux.HandleFunc("POST /api/v1/goals", middleware.RequireAdmin(middleware.RequireCSRF(catalogWrites.wrap(h.createCatalogTerm(CatalogGoals)))))
}
