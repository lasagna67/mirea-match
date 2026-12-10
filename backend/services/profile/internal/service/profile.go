package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/lasagna67/mirea-match/backend/services/profile/internal/dto"
	profileerrors "github.com/lasagna67/mirea-match/backend/services/profile/internal/errors"
	"github.com/lasagna67/mirea-match/backend/services/profile/internal/repo"
)

// Service exposes profile and catalog operations to the delivery layer.
type Service interface {
	GetOwnProfile(ctx context.Context, userID string) (dto.OwnProfile, error)
	GetPublicProfile(ctx context.Context, viewerID, profileUserID string) (dto.PublicProfile, error)
	ReplaceOwnProfile(ctx context.Context, userID string, changes dto.Changes) (result dto.OwnProfile, created bool, err error)
	UpdateOwnProfile(ctx context.Context, userID string, changes dto.Changes) (dto.OwnProfile, error)
	UpdatePrivacy(ctx context.Context, userID string, changes dto.PrivacyChanges) (dto.Privacy, error)
	UploadAvatar(ctx context.Context, userID string, avatarURL string) (string, error)
	RemoveAvatar(ctx context.Context, userID string) error
	UploadResume(ctx context.Context, userID string, resumeURL string) (string, error)
	RemoveResume(ctx context.Context, userID string) error
	ListCatalog(ctx context.Context, userID string, kind dto.CatalogKind, query dto.CatalogQuery) (dto.CatalogPage, error)
	CreateCatalogTerm(ctx context.Context, userID string, kind dto.CatalogKind, term dto.CatalogTermInput) (result dto.CatalogTerm, created bool, err error)
}

type MatchCheck func(ctx context.Context, viewerID, profileUserID string) (bool, error)

type ProfileService struct {
	repository     repo.Repository
	hasActiveMatch MatchCheck
}

var _ Service = (*ProfileService)(nil)

func NewService(repository repo.Repository) *ProfileService {
	return NewServiceWithMatchChecker(repository, nil)
}

func NewServiceWithMatchChecker(repository repo.Repository, hasActiveMatch MatchCheck) *ProfileService {
	return &ProfileService{repository: repository, hasActiveMatch: hasActiveMatch}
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
	return ownProfile(profile), nil
}

func (s *ProfileService) ReplaceOwnProfile(ctx context.Context, userID string, changes dto.Changes) (dto.OwnProfile, bool, error) {
	profile, created, err := s.repository.ReplaceProfile(ctx, userID, changes)
	if err != nil {
		return dto.OwnProfile{}, false, err
	}
	return ownProfile(profile), created, nil
}

func (s *ProfileService) UpdateOwnProfile(ctx context.Context, userID string, changes dto.Changes) (dto.OwnProfile, error) {
	profile, err := s.repository.UpdateProfile(ctx, userID, changes)
	if err != nil {
		return dto.OwnProfile{}, err
	}
	return ownProfile(profile), nil
}

func (s *ProfileService) UpdatePrivacy(ctx context.Context, userID string, changes dto.PrivacyChanges) (dto.Privacy, error) {
	if changes.DiscoveryEnabled == nil && changes.ShowAcademicGroup == nil &&
		changes.ProfileAccess == nil && changes.DiscoveryPaused == nil {
		return dto.Privacy{}, profileerrors.ErrInvalidPrivacyChanges
	}
	if changes.ProfileAccess != nil && *changes.ProfileAccess != "LINKS" && *changes.ProfileAccess != "MATCHES_ONLY" {
		return dto.Privacy{}, profileerrors.ErrInvalidPrivacyChanges
	}
	return s.repository.UpdatePrivacy(ctx, userID, changes)
}

func (s *ProfileService) UploadAvatar(ctx context.Context, userID string, avatarURL string) (string, error) {
	avatarURL = strings.TrimSpace(avatarURL)
	if avatarURL == "" {
		return "", profileerrors.ErrInvalidAvatarLink
	}
	if err := s.repository.SetAvatarLink(ctx, userID, &avatarURL); err != nil {
		return "", err
	}
	return avatarURL, nil
}

func (s *ProfileService) RemoveAvatar(ctx context.Context, userID string) error {
	return s.repository.SetAvatarLink(ctx, userID, nil)
}

func (s *ProfileService) UploadResume(ctx context.Context, userID string, resumeURL string) (string, error) {
	resumeURL = strings.TrimSpace(resumeURL)
	if resumeURL == "" {
		return "", profileerrors.ErrInvalidResumeLink
	}
	if err := s.repository.SetResumeLink(ctx, userID, &resumeURL); err != nil {
		return "", err
	}
	return resumeURL, nil
}

func (s *ProfileService) RemoveResume(ctx context.Context, userID string) error {
	return s.repository.SetResumeLink(ctx, userID, nil)
}

func (s *ProfileService) ListCatalog(ctx context.Context, userID string, kind dto.CatalogKind, query dto.CatalogQuery) (dto.CatalogPage, error) {
	if userID == "" {
		return dto.CatalogPage{}, profileerrors.ErrViewerRequired
	}
	query.Query = strings.TrimSpace(query.Query)
	if query.Limit == 0 {
		query.Limit = 20
	}
	if query.Limit < 1 || query.Limit > 100 || !utf8.ValidString(query.Query) || utf8.RuneCountInString(query.Query) > 80 {
		return dto.CatalogPage{}, profileerrors.ErrInvalidCatalogInput
	}
	if query.EventID != "" && !validCatalogEventID(query.EventID) {
		return dto.CatalogPage{}, profileerrors.ErrInvalidCatalogInput
	}
	return s.repository.ListCatalog(ctx, kind, query)
}

func (s *ProfileService) CreateCatalogTerm(ctx context.Context, userID string, kind dto.CatalogKind, term dto.CatalogTermInput) (dto.CatalogTerm, bool, error) {
	if userID == "" {
		return dto.CatalogTerm{}, false, profileerrors.ErrViewerRequired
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
		if term.EventID == nil || !validCatalogEventID(*term.EventID) {
			return dto.CatalogTerm{}, false, profileerrors.ErrInvalidCatalogInput
		}
	default:
		return dto.CatalogTerm{}, false, profileerrors.ErrInvalidCatalogInput
	}
	return s.repository.CreateCatalogTerm(ctx, kind, term)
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
	if strings.TrimSpace(result.FirstName) != "" && strings.TrimSpace(result.LastName) != "" &&
		strings.TrimSpace(result.Institute) != "" && strings.TrimSpace(result.AcademicGroup) != "" &&
		result.Course >= 1 && result.Course <= 6 {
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
	if err := s.checkPublicAccess(ctx, viewerID, profile); err != nil {
		return dto.PublicProfile{}, err
	}

	displayName := strings.TrimSpace(strings.TrimSpace(profile.FirstName) + " " + strings.TrimSpace(profile.LastName))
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

	result := dto.PublicProfile{
		UserID:      profile.UserID,
		DisplayName: displayName,
		AvatarURL:   profile.AvatarLink,
		Bio:         profile.Description,
		Tags:        tags,
		Goals:       goals,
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
	return result, nil
}

func (s *ProfileService) checkPublicAccess(ctx context.Context, viewerID string, profile dto.Profile) error {
	if strings.EqualFold(viewerID, profile.UserID) || profile.Privacy.ProfileAccess == "LINKS" {
		return nil
	}
	if profile.Privacy.ProfileAccess != "MATCHES_ONLY" {
		return profileerrors.ErrProfileNotFound
	}
	if s.hasActiveMatch == nil {
		return profileerrors.ErrMatchCheckUnavailable
	}
	matched, err := s.hasActiveMatch(ctx, viewerID, profile.UserID)
	if err != nil {
		return fmt.Errorf("%w: %w", profileerrors.ErrMatchCheckUnavailable, err)
	}
	if !matched {
		return profileerrors.ErrProfileNotFound
	}
	return nil
}
