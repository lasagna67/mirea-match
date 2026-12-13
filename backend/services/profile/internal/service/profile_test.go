package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/profile/internal/dto"
	profileerrors "github.com/lasagna67/mirea-match/backend/services/profile/internal/errors"
)

func TestGetOwnProfile(t *testing.T) {
	const userID = "00000000-0000-0000-0000-000000000001"

	t.Run("missing profile", func(t *testing.T) {
		svc := NewService(profileReaderStub{err: profileerrors.ErrProfileNotFound})
		got, err := svc.GetOwnProfile(context.Background(), userID)
		if err != nil || got.UserID != userID || got.State != "INCOMPLETE" ||
			!got.Privacy.DiscoveryEnabled || got.Privacy.ProfileAccess != "MATCHES_ONLY" {
			t.Fatalf("GetOwnProfile() = %+v, %v", got, err)
		}
	})

	t.Run("saved profile", func(t *testing.T) {
		course, institute, group := 2, "Institute", "Group"
		bio, avatar := "Looking for a team", "/avatars/profile.png"
		telegram, portfolio := "@anna_dev", "https://example.org/anna"
		svc := NewService(profileReaderStub{profile: dto.Profile{
			UserID: userID, FirstName: "Anna", LastName: "Petrova",
			Course: &course, Institute: &institute, AcademicGroup: &group,
			Description: &bio, AvatarLink: &avatar,
			Telegram: &telegram, PortfolioURL: &portfolio,
			TagIDs: []string{"tag"}, GoalIDs: []string{"goal"}, InterestedEventIDs: []string{"event"},
			Privacy: dto.Privacy{ProfileAccess: "LINKS"},
		}})
		got, err := svc.GetOwnProfile(context.Background(), userID)
		if err != nil || got.State != "INCOMPLETE" || got.Course != course ||
			got.Institute != institute || got.AcademicGroup != group || got.Bio != &bio ||
			got.AvatarURL != &avatar || got.Privacy.ProfileAccess != "LINKS" ||
			got.Privacy.DiscoveryEnabled || len(got.TagIDs) != 1 || len(got.GoalIDs) != 1 ||
			len(got.InterestedEventIDs) != 1 || got.Telegram != &telegram || got.PortfolioURL != &portfolio {
			t.Fatalf("GetOwnProfile() = %+v, %v", got, err)
		}
	})

	t.Run("database error", func(t *testing.T) {
		want := errors.New("database unavailable")
		svc := NewService(profileReaderStub{err: want})
		if _, err := svc.GetOwnProfile(context.Background(), userID); !errors.Is(err, want) {
			t.Fatalf("GetOwnProfile() error = %v, want %v", err, want)
		}
	})
}

type profileReaderStub struct {
	profile       dto.Profile
	previews      []dto.Profile
	err           error
	setAvatarLink func(userID string, link *string) error
	setResumeLink func(userID string, link *string) error
	photos        []dto.ProfilePhoto
	savePhoto     func(userID string, position int, key string) (dto.ProfilePhoto, error)
	schedulePhoto func(key string, delay time.Duration) error
}

func (r profileReaderStub) SetAvatarLink(_ context.Context, userID string, link *string) error {
	return r.setAvatarLink(userID, link)
}

func (r profileReaderStub) SaveProfilePhoto(_ context.Context, userID string, position int, key string) (dto.ProfilePhoto, error) {
	return r.savePhoto(userID, position, key)
}

func (r profileReaderStub) GetProfilePhotos(context.Context, string) ([]dto.ProfilePhoto, error) {
	return r.photos, r.err
}

func (profileReaderStub) DeleteProfilePhoto(context.Context, string, int) error {
	panic("unexpected DeleteProfilePhoto call")
}

func (r profileReaderStub) SchedulePhotoCleanup(_ context.Context, key string, delay time.Duration) error {
	if r.schedulePhoto != nil {
		return r.schedulePhoto(key, delay)
	}
	return nil
}

func (r profileReaderStub) SetResumeLink(ctx context.Context, userID string, link *string, verify func(context.Context, string) error) error {
	if link != nil {
		if err := verify(ctx, *link); err != nil {
			return err
		}
	}
	return r.setResumeLink(userID, link)
}

func TestAvatarLink(t *testing.T) {
	const userID = "00000000-0000-0000-0000-000000000001"
	const avatarKey = "avatars/user-" + userID + "/upload-1-example"
	ctx := context.Background()
	var savedLink *string
	svc := NewServiceWithStorage(profileReaderStub{setAvatarLink: func(id string, link *string) error {
		if id != userID {
			t.Fatalf("SetAvatarLink() received user ID %q, want %q", id, userID)
		}
		savedLink = link
		return nil
	}}, mediaStorageStub{exists: true})

	got, err := svc.UploadAvatar(ctx, userID, avatarKey)
	if err != nil || got != avatarKey || savedLink == nil || !strings.HasPrefix(*savedLink, mediaKeyPrefix(avatarDirectory, userID)+"photo-") {
		t.Fatalf("UploadAvatar() = %q, %v, stored link = %v", got, err, savedLink)
	}
	if err := svc.RemoveAvatar(ctx, userID); err != nil || savedLink != nil {
		t.Fatalf("RemoveAvatar() = %v, stored link = %v", err, savedLink)
	}
}

func TestAvatarLinkErrors(t *testing.T) {
	ctx := context.Background()
	const userID = "00000000-0000-0000-0000-000000000001"
	svc := NewService(profileReaderStub{})
	if got, err := svc.UploadAvatar(ctx, userID, "  "); got != "" || !errors.Is(err, profileerrors.ErrInvalidMediaObjectKey) {
		t.Fatalf("UploadAvatar() with a blank link = %q, %v", got, err)
	}

	svc = NewServiceWithStorage(profileReaderStub{setAvatarLink: func(string, *string) error {
		return profileerrors.ErrProfileNotFound
	}}, mediaStorageStub{exists: true})
	if got, err := svc.UploadAvatar(ctx, userID, "avatars/user-"+userID+"/example.webp"); got != "" || !errors.Is(err, profileerrors.ErrInvalidMediaObjectKey) {
		t.Fatalf("UploadAvatar() with a legacy key = %q, %v", got, err)
	}
	if got, err := svc.UploadAvatar(ctx, userID, "avatars/user-"+userID+"/upload-1-example"); got != "" || !errors.Is(err, profileerrors.ErrProfileNotFound) {
		t.Fatalf("UploadAvatar() for a missing profile = %q, %v", got, err)
	}
	if err := svc.RemoveAvatar(ctx, userID); !errors.Is(err, profileerrors.ErrProfileNotFound) {
		t.Fatalf("RemoveAvatar() for a missing profile = %v", err)
	}
}

func TestResumeLink(t *testing.T) {
	ctx := context.Background()
	const userID = "00000000-0000-0000-0000-000000000001"
	const resumeKey = "resumes/user-" + userID + "/example.pdf"
	var savedLink *string
	svc := NewServiceWithStorage(profileReaderStub{setResumeLink: func(id string, link *string) error {
		if id != userID {
			t.Fatalf("SetResumeLink() received user ID %q, want %q", id, userID)
		}
		savedLink = link
		return nil
	}}, mediaStorageStub{exists: true})

	got, err := svc.UploadResume(ctx, userID, resumeKey)
	if err != nil || got != resumeKey || savedLink == nil || *savedLink != resumeKey {
		t.Fatalf("UploadResume() = %q, %v, stored link = %v", got, err, savedLink)
	}
	if got, err := svc.UploadResume(ctx, userID, "  "); got != "" || !errors.Is(err, profileerrors.ErrInvalidMediaObjectKey) || savedLink == nil || *savedLink != resumeKey {
		t.Fatalf("UploadResume() with a blank link = %q, %v, stored link = %v", got, err, savedLink)
	}
	if err := svc.RemoveResume(ctx, userID); err != nil || savedLink != nil {
		t.Fatalf("RemoveResume() = %v, stored link = %v", err, savedLink)
	}

	svc = NewServiceWithStorage(profileReaderStub{setResumeLink: func(string, *string) error {
		return profileerrors.ErrProfileNotFound
	}}, mediaStorageStub{exists: true})
	if got, err := svc.UploadResume(ctx, userID, resumeKey); got != "" || !errors.Is(err, profileerrors.ErrProfileNotFound) {
		t.Fatalf("UploadResume() for a missing profile = %q, %v", got, err)
	}
	if err := svc.RemoveResume(ctx, userID); !errors.Is(err, profileerrors.ErrProfileNotFound) {
		t.Fatalf("RemoveResume() for a missing profile = %v", err)
	}
}

func TestCatalogOperations(t *testing.T) {
	svc := NewService(profileReaderStub{})
	ctx := context.Background()
	page, err := svc.ListCatalog(ctx, "owner", dto.CatalogTags, dto.CatalogQuery{Query: " Go ", TagType: dto.TagSkill})
	if err != nil || len(page.Items) != 1 || page.Items[0].Title != "Go" || page.Items[0].TagType != dto.TagSkill {
		t.Fatalf("ListCatalog() = %+v, %v", page, err)
	}
	term, created, err := svc.CreateCatalogTerm(ctx, "owner", "ADMIN", dto.CatalogGoals, dto.CatalogTermInput{Title: " Go ", Scope: "GLOBAL"})
	if err != nil || !created || term.Title != "Go" {
		t.Fatalf("CreateCatalogTerm() = %+v, %v, %v", term, created, err)
	}
	if _, _, err := svc.CreateCatalogTerm(ctx, "owner", "ADMIN", dto.CatalogTags, dto.CatalogTermInput{Title: "Go", Scope: "EVENT", TagType: dto.TagSkill}); !errors.Is(err, profileerrors.ErrInvalidCatalogInput) {
		t.Fatalf("CreateCatalogTerm() error = %v", err)
	}
	term, created, err = svc.CreateCatalogTerm(ctx, "owner", "ADMIN", dto.CatalogTags, dto.CatalogTermInput{Title: "Go", Scope: "GLOBAL", TagType: dto.TagInterest})
	if err != nil || !created || term.TagType != dto.TagInterest {
		t.Fatalf("CreateCatalogTerm() = %+v, %v, %v", term, created, err)
	}
}

func TestCatalogRejectsInvalidTagTypes(t *testing.T) {
	svc := NewService(nil)
	for _, tt := range []struct {
		kind    dto.CatalogKind
		tagType dto.TagType
	}{
		{dto.CatalogTags, "UNKNOWN"},
		{dto.CatalogGoals, dto.TagSkill},
	} {
		if _, err := svc.ListCatalog(t.Context(), "owner", tt.kind, dto.CatalogQuery{TagType: tt.tagType}); !errors.Is(err, profileerrors.ErrInvalidCatalogInput) {
			t.Errorf("ListCatalog(%q, %q) error = %v", tt.kind, tt.tagType, err)
		}
		if _, _, err := svc.CreateCatalogTerm(t.Context(), "owner", "ADMIN", tt.kind, dto.CatalogTermInput{Title: "Go", Scope: "GLOBAL", TagType: tt.tagType}); !errors.Is(err, profileerrors.ErrInvalidCatalogInput) {
			t.Errorf("CreateCatalogTerm(%q, %q) error = %v", tt.kind, tt.tagType, err)
		}
	}
}

func TestGoalsRejectEventScope(t *testing.T) {
	svc := NewService(nil)
	ctx := t.Context()
	const eventID = "692eb923-518b-4b6a-9c44-71ac6727497e"
	if _, err := svc.ListCatalog(ctx, "owner", dto.CatalogGoals, dto.CatalogQuery{EventID: eventID}); !errors.Is(err, profileerrors.ErrInvalidCatalogInput) {
		t.Fatalf("list goals with eventId: %v", err)
	}
	for _, scope := range []string{"GLOBAL", "EVENT"} {
		input := dto.CatalogTermInput{Title: "Go", Scope: scope, EventID: new(eventID)}
		if _, _, err := svc.CreateCatalogTerm(ctx, "owner", "ADMIN", dto.CatalogGoals, input); !errors.Is(err, profileerrors.ErrInvalidCatalogInput) {
			t.Errorf("create %s goal with eventId: %v", scope, err)
		}
	}
}

func TestTagSearchRejectsInvalidFilters(t *testing.T) {
	svc := NewService(nil)
	for _, query := range []dto.CatalogQuery{
		{Query: "Python", Limit: 101},
		{Query: "Python", EventID: "bad-id"},
		{Query: "Py\x00thon"},
	} {
		if _, err := svc.ListCatalog(t.Context(), "owner", dto.CatalogTags, query); !errors.Is(err, profileerrors.ErrInvalidCatalogInput) {
			t.Errorf("ListCatalog(%+v) error = %v; want invalid input", query, err)
		}
	}
}

func TestCreateCatalogTermRequiresAdmin(t *testing.T) {
	svc := NewService(nil)
	for _, kind := range []dto.CatalogKind{dto.CatalogTags, dto.CatalogGoals} {
		for _, role := range []string{"", "STUDENT", "TEACHER"} {
			if _, _, err := svc.CreateCatalogTerm(t.Context(), "owner", role, kind, dto.CatalogTermInput{}); !errors.Is(err, profileerrors.ErrCatalogAdminRequired) {
				t.Errorf("CreateCatalogTerm(%q, %q) error = %v", kind, role, err)
			}
		}
	}
}

func (r profileReaderStub) SearchTags(_ context.Context, query dto.CatalogQuery) (dto.CatalogPage, error) {
	if query.Limit != 20 {
		return dto.CatalogPage{}, errors.New("unexpected catalog limit")
	}
	return dto.CatalogPage{Items: []dto.CatalogTerm{{Title: query.Query, TagType: query.TagType}}}, r.err
}

func (r profileReaderStub) ListCatalog(_ context.Context, _ dto.CatalogKind, _ dto.CatalogQuery) (dto.CatalogPage, error) {
	return dto.CatalogPage{}, r.err
}

func (r profileReaderStub) CreateCatalogTerm(_ context.Context, _ dto.CatalogKind, term dto.CatalogTermInput) (dto.CatalogTerm, bool, error) {
	return dto.CatalogTerm{Title: term.Title, TagType: term.TagType}, r.err == nil, r.err
}

func TestUpdatePrivacy(t *testing.T) {
	disabled := false
	svc := NewService(profileReaderStub{profile: dto.Profile{Privacy: dto.Privacy{
		DiscoveryEnabled: true, ShowAcademicGroup: true, ProfileAccess: "LINKS",
	}}})
	got, err := svc.UpdatePrivacy(context.Background(), "owner", dto.PrivacyChanges{DiscoveryEnabled: &disabled})
	if err != nil || got.DiscoveryEnabled || !got.ShowAcademicGroup || got.ProfileAccess != "LINKS" {
		t.Fatalf("UpdatePrivacy() = %+v, %v", got, err)
	}

	invalidMode := "EVERYONE"
	for _, changes := range []dto.PrivacyChanges{{}, {ProfileAccess: &invalidMode}} {
		if _, err := svc.UpdatePrivacy(context.Background(), "owner", changes); !errors.Is(err, profileerrors.ErrInvalidPrivacyChanges) {
			t.Fatalf("UpdatePrivacy(%+v) error = %v", changes, err)
		}
	}
}

func (r profileReaderStub) UpdatePrivacy(_ context.Context, _ string, changes dto.PrivacyChanges) (dto.Privacy, error) {
	result := r.profile.Privacy
	if changes.DiscoveryEnabled != nil {
		result.DiscoveryEnabled = *changes.DiscoveryEnabled
	}
	return result, r.err
}

func TestWriteOwnProfile(t *testing.T) {
	bio := "Updated bio"
	changes := dto.Changes{Bio: &bio}
	svc := NewService(profileReaderStub{profile: dto.Profile{UserID: "owner", Description: &bio}})

	replaced, created, err := svc.ReplaceOwnProfile(context.Background(), "owner", changes)
	if err != nil || !created || replaced.Bio != &bio || replaced.State != "INCOMPLETE" {
		t.Fatalf("ReplaceOwnProfile() = %+v, %v, %v", replaced, created, err)
	}
	updated, err := svc.UpdateOwnProfile(context.Background(), "owner", changes)
	if err != nil || updated.Bio != &bio || updated.UserID != "owner" {
		t.Fatalf("UpdateOwnProfile() = %+v, %v", updated, err)
	}

	svc = NewService(profileReaderStub{err: profileerrors.ErrProfileNotFound})
	if _, err := svc.UpdateOwnProfile(context.Background(), "missing", changes); !errors.Is(err, profileerrors.ErrProfileNotFound) {
		t.Fatalf("UpdateOwnProfile() error = %v", err)
	}
}

func (r profileReaderStub) ReplaceProfile(context.Context, string, dto.Changes) (dto.Profile, bool, error) {
	return r.profile, r.err == nil, r.err
}

func (r profileReaderStub) UpdateProfile(context.Context, string, dto.Changes) (dto.Profile, error) {
	return r.profile, r.err
}

func (r profileReaderStub) GetProfile(context.Context, string) (dto.Profile, error) {
	return r.profile, r.err
}

func (r profileReaderStub) GetProfilePreviews(context.Context, string, []string) ([]dto.Profile, error) {
	return r.previews, r.err
}

func (r profileReaderStub) GetCatalogTerms(_ context.Context, kind dto.CatalogKind, ids []string) ([]dto.CatalogTerm, error) {
	terms := make([]dto.CatalogTerm, 0, len(ids))
	for _, id := range ids {
		terms = append(terms, dto.CatalogTerm{ID: id, Title: string(kind), Scope: "GLOBAL"})
	}
	return terms, nil
}

func TestGetPublicProfile(t *testing.T) {
	const owner = "owner"
	const viewer = "viewer"
	group := "Private group"
	telegram, portfolio := "@anna_dev", "https://www.behance.net/anna"

	for _, tt := range []struct {
		name, viewer, access string
		matches              MatchCheck
		wantContacts         bool
		wantErr              error
	}{
		{name: "unauthenticated", access: "LINKS", wantErr: profileerrors.ErrViewerRequired},
		{name: "links", viewer: viewer, access: "LINKS"},
		{name: "links with active match", viewer: viewer, access: "LINKS", matches: matchCheckerStub(true), wantContacts: true},
		{name: "owner", viewer: owner, access: "MATCHES_ONLY", wantContacts: true},
		{name: "matched", viewer: viewer, access: "MATCHES_ONLY", matches: matchCheckerStub(true), wantContacts: true},
		{name: "unmatched", viewer: viewer, access: "MATCHES_ONLY", matches: matchCheckerStub(false), wantErr: profileerrors.ErrProfileNotFound},
		{name: "unavailable checker", viewer: viewer, access: "MATCHES_ONLY", wantErr: profileerrors.ErrMatchCheckUnavailable},
		{name: "unknown access", viewer: viewer, access: "unknown", wantErr: profileerrors.ErrProfileNotFound},
	} {
		t.Run(tt.name, func(t *testing.T) {
			reader := profileReaderStub{profile: dto.Profile{
				UserID: owner, FirstName: "Anna", LastName: "Petrova", AcademicGroup: &group,
				Telegram: &telegram, PortfolioURL: &portfolio,
				TagIDs: []string{"tag"}, GoalIDs: []string{"goal"},
				InterestedEventIDs: []string{"event"},
				Privacy:            dto.Privacy{ProfileAccess: tt.access},
			}}
			svc := NewServiceWithMatchChecker(reader, tt.matches)
			got, err := svc.GetPublicProfile(context.Background(), tt.viewer, owner)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("GetPublicProfile() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr == nil && (got.UserID != owner || got.DisplayName != "Anna Petrova" ||
				got.AcademicGroup != "" || len(got.Tags) != 1 || got.Tags[0].ID != "tag" ||
				len(got.InterestedEventIDs) != 1 || got.InterestedEventIDs[0] != "event" ||
				len(got.Goals) != 1 || got.Goals[0].ID != "goal") {
				t.Fatalf("unexpected public profile: %+v", got)
			}
			if tt.wantContacts {
				if got.Telegram != &telegram || got.PortfolioURL != &portfolio {
					t.Fatalf("expected both contacts for %q", tt.name)
				}
			} else if got.Telegram != nil || got.PortfolioURL != nil {
				t.Fatalf("expected contacts to be hidden for %q", tt.name)
			}
		})
	}
}

func matchCheckerStub(matched bool) MatchCheck {
	return func(_ context.Context, viewerID, profileUserID string) (bool, error) {
		if viewerID != "viewer" || profileUserID != "owner" {
			return false, errors.New("unexpected match participants")
		}
		return matched, nil
	}
}
