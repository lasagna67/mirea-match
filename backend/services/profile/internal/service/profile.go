package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/lasagna67/mirea-match/backend/pkg/minio"
	"github.com/lasagna67/mirea-match/backend/services/profile/internal/dto"
	profileerrors "github.com/lasagna67/mirea-match/backend/services/profile/internal/errors"
	"github.com/lasagna67/mirea-match/backend/services/profile/internal/repo"
)

// Service exposes profile and catalog operations to the delivery layer.
type Service interface {
	GetOwnProfile(ctx context.Context, userID string) (dto.OwnProfile, error)
	GetPublicProfile(ctx context.Context, viewerID, profileUserID string) (dto.PublicProfile, error)
	BatchGetPublicProfiles(ctx context.Context, viewerID string, userIDs []string) ([]dto.PublicProfilePreview, error)
	ReplaceOwnProfile(ctx context.Context, userID string, changes dto.Changes) (result dto.OwnProfile, created bool, err error)
	UpdateOwnProfile(ctx context.Context, userID string, changes dto.Changes) (dto.OwnProfile, error)
	UpdatePrivacy(ctx context.Context, userID string, changes dto.PrivacyChanges) (dto.Privacy, error)
	GenerateAvatarUploadURL(ctx context.Context, userID string, fileSize, maxSize int64) (objectKey, uploadURL string, err error)
	GenerateAvatarDownloadURL(ctx context.Context, userID, objectKey string) (string, error)
	GenerateAvatarDeleteURL(ctx context.Context, userID, objectKey string) (string, error)
	UploadAvatar(ctx context.Context, userID string, objectKey string) (string, error)
	RemoveAvatar(ctx context.Context, userID string) error
	GeneratePhotoUploadURL(ctx context.Context, userID string, position int, fileSize int64) (string, string, error)
	UploadPhoto(ctx context.Context, userID string, position int, key string) error
	RemovePhoto(ctx context.Context, userID string, position int) error
	GenerateResumeUploadURL(ctx context.Context, userID string, fileSize, maxSize int64) (objectKey, uploadURL string, err error)
	GenerateResumeDownloadURL(ctx context.Context, userID, objectKey string) (string, error)
	GenerateResumeDeleteURL(ctx context.Context, userID, objectKey string) (string, error)
	UploadResume(ctx context.Context, userID string, objectKey string) (string, error)
	RemoveResume(ctx context.Context, userID string) error
	ListCatalog(ctx context.Context, userID string, kind dto.CatalogKind, query dto.CatalogQuery) (dto.CatalogPage, error)
	CreateCatalogTerm(ctx context.Context, userID, role string, kind dto.CatalogKind, term dto.CatalogTermInput) (result dto.CatalogTerm, created bool, err error)
}

type MatchCheck func(ctx context.Context, viewerID, profileUserID string) (bool, error)

type ProfileService struct {
	repository     repo.Repository
	hasActiveMatch MatchCheck
	minio          minio.Storage
}

var _ Service = (*ProfileService)(nil)

func NewService(repository repo.Repository) *ProfileService {
	return NewServiceWithMatchChecker(repository, nil)
}

func NewServiceWithMatchChecker(repository repo.Repository, hasActiveMatch MatchCheck) *ProfileService {
	return &ProfileService{repository: repository, hasActiveMatch: hasActiveMatch}
}

func NewServiceWithStorage(repository repo.Repository, storage minio.Storage) *ProfileService {
	return NewServiceWithStorageAndMatchChecker(repository, storage, nil)
}

func NewServiceWithStorageAndMatchChecker(repository repo.Repository, storage minio.Storage, checker MatchCheck) *ProfileService {
	return &ProfileService{repository: repository, minio: storage, hasActiveMatch: checker}
}

func (s *ProfileService) GetOwnProfile(ctx context.Context, userID string) (dto.OwnProfile, error) {
	profile, err := s.repository.GetProfile(ctx, userID)
	if errors.Is(err, profileerrors.ErrProfileNotFound) {
		return dto.OwnProfile{
			UserID: userID,
			State:  "INCOMPLETE",
			Privacy: dto.Privacy{
				DiscoveryEnabled: true,
				ProfileAccess:    "MATCHES_ONLY",
			},
		}, nil
	}
	if err != nil {
		return dto.OwnProfile{}, err
	}
	return s.ownProfileWithMedia(ctx, profile)
}

func (s *ProfileService) ReplaceOwnProfile(ctx context.Context, userID string, changes dto.Changes) (dto.OwnProfile, bool, error) {
	if err := validateContactChanges(changes); err != nil {
		return dto.OwnProfile{}, false, err
	}
	profile, created, err := s.repository.ReplaceProfile(ctx, userID, changes)
	if err != nil {
		return dto.OwnProfile{}, false, err
	}
	result, err := s.ownProfileWithMedia(ctx, profile)
	return result, created, err
}

func (s *ProfileService) UpdateOwnProfile(ctx context.Context, userID string, changes dto.Changes) (dto.OwnProfile, error) {
	if err := validateContactChanges(changes); err != nil {
		return dto.OwnProfile{}, err
	}
	profile, err := s.repository.UpdateProfile(ctx, userID, changes)
	if err != nil {
		return dto.OwnProfile{}, err
	}
	return s.ownProfileWithMedia(ctx, profile)
}

func (s *ProfileService) UpdatePrivacy(ctx context.Context, userID string, changes dto.PrivacyChanges) (dto.Privacy, error) {
	if changes.DiscoveryEnabled == nil && changes.ShowAcademicGroup == nil && changes.ProfileAccess == nil {
		return dto.Privacy{}, profileerrors.ErrInvalidPrivacyChanges
	}
	if changes.ProfileAccess != nil && *changes.ProfileAccess != "LINKS" && *changes.ProfileAccess != "MATCHES_ONLY" {
		return dto.Privacy{}, profileerrors.ErrInvalidPrivacyChanges
	}
	return s.repository.UpdatePrivacy(ctx, userID, changes)
}

func (s *ProfileService) UploadAvatar(ctx context.Context, userID string, objectKey string) (string, error) {
	published, err := s.publishPhoto(ctx, userID, 1, objectKey)
	if err != nil {
		return "", err
	}
	if err := s.repository.SetAvatarLink(ctx, userID, &published); err != nil {
		return "", err
	}
	return objectKey, nil
}

func (s *ProfileService) RemoveAvatar(ctx context.Context, userID string) error {
	return s.repository.SetAvatarLink(ctx, userID, nil)
}

func (s *ProfileService) UploadResume(ctx context.Context, userID string, objectKey string) (string, error) {
	if err := s.checkMediaKey(resumeDirectory, userID, objectKey); err != nil {
		return "", err
	}
	if err := s.repository.SetResumeLink(ctx, userID, &objectKey, s.verifyResumeObject); err != nil {
		return "", err
	}
	return objectKey, nil
}

func (s *ProfileService) RemoveResume(ctx context.Context, userID string) error {
	return s.repository.SetResumeLink(ctx, userID, nil, nil)
}

func (s *ProfileService) ListCatalog(ctx context.Context, userID string, kind dto.CatalogKind, query dto.CatalogQuery) (dto.CatalogPage, error) {
	if userID == "" {
		return dto.CatalogPage{}, profileerrors.ErrViewerRequired
	}
	query.Query = strings.TrimSpace(query.Query)
	if query.Limit == 0 {
		query.Limit = 20
	}
	if query.Limit < 1 || query.Limit > 100 || !utf8.ValidString(query.Query) ||
		utf8.RuneCountInString(query.Query) > 80 || strings.ContainsRune(query.Query, 0) {
		return dto.CatalogPage{}, profileerrors.ErrInvalidCatalogInput
	}
	if query.EventID != "" && (kind != dto.CatalogTags || !validCatalogEventID(query.EventID)) {
		return dto.CatalogPage{}, profileerrors.ErrInvalidCatalogInput
	}
	if query.TagType != "" && (kind != dto.CatalogTags || !validTagType(query.TagType)) {
		return dto.CatalogPage{}, profileerrors.ErrInvalidCatalogInput
	}
	if kind == dto.CatalogTags && (query.Query != "" || query.TagType != "" || query.EventID != "") {
		return s.repository.SearchTags(ctx, query)
	}
	return s.repository.ListCatalog(ctx, kind, query)
}

func (s *ProfileService) CreateCatalogTerm(ctx context.Context, userID, role string, kind dto.CatalogKind, term dto.CatalogTermInput) (dto.CatalogTerm, bool, error) {
	if userID == "" {
		return dto.CatalogTerm{}, false, profileerrors.ErrViewerRequired
	}
	if role != "ADMIN" {
		return dto.CatalogTerm{}, false, profileerrors.ErrCatalogAdminRequired
	}
	if kind == dto.CatalogTags && !validTagType(term.TagType) || kind != dto.CatalogTags && term.TagType != "" {
		return dto.CatalogTerm{}, false, profileerrors.ErrInvalidCatalogInput
	}
	term.Title = strings.TrimSpace(term.Title)
	if !utf8.ValidString(term.Title) || term.Title == "" || utf8.RuneCountInString(term.Title) > 80 {
		return dto.CatalogTerm{}, false, profileerrors.ErrInvalidCatalogInput
	}
	switch term.Scope {
	case "GLOBAL":
		if term.EventID != nil {
			return dto.CatalogTerm{}, false, profileerrors.ErrInvalidCatalogInput
		}
	case "EVENT":
		if kind != dto.CatalogTags || term.EventID == nil || !validCatalogEventID(*term.EventID) {
			return dto.CatalogTerm{}, false, profileerrors.ErrInvalidCatalogInput
		}
	default:
		return dto.CatalogTerm{}, false, profileerrors.ErrInvalidCatalogInput
	}
	return s.repository.CreateCatalogTerm(ctx, kind, term)
}

func validTagType(tagType dto.TagType) bool {
	return tagType == dto.TagInterest || tagType == dto.TagSkill
}

func validCatalogEventID(id string) bool {
	var value pgtype.UUID
	return value.Scan(id) == nil
}

func ownProfile(profile dto.Profile) dto.OwnProfile {
	result := dto.OwnProfile{
		UserID:             profile.UserID,
		FirstName:          profile.FirstName,
		LastName:           profile.LastName,
		Bio:                profile.Description,
		Telegram:           profile.Telegram,
		PortfolioURL:       profile.PortfolioURL,
		TagIDs:             profile.TagIDs,
		GoalIDs:            profile.GoalIDs,
		InterestedEventIDs: profile.InterestedEventIDs,
		AvatarURL:          profile.AvatarLink,
		State:              "INCOMPLETE",
		Privacy:            profile.Privacy,
	}
	if profile.Institute != nil {
		result.Institute = *profile.Institute
	}
	if profile.AcademicGroup != nil {
		result.AcademicGroup = *profile.AcademicGroup
	}
	if profile.Course != nil {
		result.Course = *profile.Course
	}
	if len(profile.Photos) >= 1 && len(profile.Photos) <= maxPhotoPosition &&
		profile.Description != nil && strings.TrimSpace(*profile.Description) != "" &&
		slices.Contains(profile.GlobalTagTypes, dto.TagInterest) && slices.Contains(profile.GlobalTagTypes, dto.TagSkill) {
		result.State = "COMPLETE"
	}
	return result
}

func (s *ProfileService) GetPublicProfile(ctx context.Context, viewerID, profileUserID string) (dto.PublicProfile, error) {
	if viewerID == "" {
		return dto.PublicProfile{}, profileerrors.ErrViewerRequired
	}

	profile, err := s.repository.GetProfile(ctx, profileUserID)
	if err != nil {
		return dto.PublicProfile{}, err
	}
	canSeePrivateFields, err := s.checkPublicAccess(ctx, viewerID, profile)
	if err != nil {
		if profile.Privacy.ProfileAccess != "MATCHES_ONLY" || !profile.Privacy.DiscoveryEnabled ||
			ownProfile(profile).State != "COMPLETE" ||
			(!errors.Is(err, profileerrors.ErrProfileNotFound) && !errors.Is(err, profileerrors.ErrMatchCheckUnavailable)) {
			return dto.PublicProfile{}, err
		}
		viewer, viewerErr := s.repository.GetProfile(ctx, viewerID)
		if viewerErr != nil {
			return dto.PublicProfile{}, viewerErr
		}
		if !viewer.Privacy.DiscoveryEnabled || ownProfile(viewer).State != "COMPLETE" {
			return dto.PublicProfile{}, err
		}
		// Discovery grants access to the nonprivate profile, never to contacts or the resume.
		canSeePrivateFields = false
	}

	displayName := profileDisplayName(profile)
	if displayName == "" {
		return dto.PublicProfile{}, profileerrors.ErrProfileNotFound
	}

	tags, err := s.repository.GetCatalogTerms(ctx, dto.CatalogTags, profile.TagIDs)
	if err != nil {
		return dto.PublicProfile{}, err
	}
	goals, err := s.repository.GetCatalogTerms(ctx, dto.CatalogGoals, profile.GoalIDs)
	if err != nil {
		return dto.PublicProfile{}, err
	}
	photos, avatarURL, err := s.photoURLs(ctx, profile)
	if err != nil {
		return dto.PublicProfile{}, err
	}
	result := dto.PublicProfile{
		UserID:             profile.UserID,
		DisplayName:        displayName,
		AvatarURL:          avatarURL,
		Photos:             photos,
		Bio:                profile.Description,
		Tags:               tags,
		Goals:              goals,
		InterestedEventIDs: profile.InterestedEventIDs,
	}
	if profile.Institute != nil {
		result.Institute = *profile.Institute
	}
	if profile.Course != nil {
		result.Course = *profile.Course
	}
	if profile.Privacy.ShowAcademicGroup && profile.AcademicGroup != nil {
		result.AcademicGroup = *profile.AcademicGroup
	}
	if canSeePrivateFields {
		result.Telegram = profile.Telegram
		result.PortfolioURL = profile.PortfolioURL
		result.ResumeURL, err = s.resumeURL(ctx, profile.UserID, profile.ResumeLink)
		if err != nil {
			return dto.PublicProfile{}, err
		}
	}
	return result, nil
}

// checkPublicAccess also reports whether the viewer may see contacts and the resume.
func (s *ProfileService) checkPublicAccess(ctx context.Context, viewerID string, profile dto.Profile) (bool, error) {
	if strings.EqualFold(viewerID, profile.UserID) {
		return true, nil
	}
	if profile.Privacy.ProfileAccess == "LINKS" {
		if s.hasActiveMatch == nil || (profile.Telegram == nil && profile.PortfolioURL == nil && profile.ResumeLink == nil) {
			return false, nil
		}
		matched, err := s.hasActiveMatch(ctx, viewerID, profile.UserID)
		return matched && err == nil, nil
	}
	if profile.Privacy.ProfileAccess != "MATCHES_ONLY" {
		return false, profileerrors.ErrProfileNotFound
	}
	if s.hasActiveMatch == nil {
		return false, profileerrors.ErrMatchCheckUnavailable
	}
	matched, err := s.hasActiveMatch(ctx, viewerID, profile.UserID)
	if err != nil {
		return false, fmt.Errorf("%w: %w", profileerrors.ErrMatchCheckUnavailable, err)
	}
	if !matched {
		return false, profileerrors.ErrProfileNotFound
	}
	return true, nil
}
