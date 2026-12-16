package service

import (
	"context"
	"errors"
	"testing"

	"github.com/lasagna67/mirea-match/backend/services/profile/internal/dto"
	profileerrors "github.com/lasagna67/mirea-match/backend/services/profile/internal/errors"
)

type discoveryProfileReader struct {
	profileReaderStub
	viewer    dto.Profile
	viewerErr error
}

func (r discoveryProfileReader) GetProfile(ctx context.Context, id string) (dto.Profile, error) {
	if id == "viewer" {
		return r.viewer, r.viewerErr
	}
	return r.profileReaderStub.GetProfile(ctx, id)
}

func TestGetPublicProfileDiscoveryBeforeMatch(t *testing.T) {
	complete := func(id string) dto.Profile {
		return dto.Profile{
			UserID: id, FirstName: "Anna", Description: new("Public bio"),
			Photos:         []dto.ProfilePhoto{{ID: "photo", Position: 1, ImageLink: "https://example.test/photo.jpg"}},
			GlobalTagTypes: []dto.TagType{dto.TagInterest, dto.TagSkill},
			TagIDs:         []string{"interest", "skill"}, GoalIDs: []string{"goal"},
			AcademicGroup: new("Private group"), Telegram: new("@private"),
			PortfolioURL: new("https://example.test/private"), ResumeLink: new("resumes/user-owner/private"),
			Privacy: dto.Privacy{ProfileAccess: "MATCHES_ONLY", DiscoveryEnabled: true},
		}
	}
	for _, tt := range []struct {
		name         string
		changeOwner  func(*dto.Profile)
		changeViewer func(*dto.Profile)
		checker      MatchCheck
		viewerErr    error
		wantErr      error
	}{
		{name: "unmatched discovery candidate", checker: matchCheckerStub(false)},
		{name: "missing checker hides private fields"},
		{name: "failed checker hides private fields", checker: func(context.Context, string, string) (bool, error) { return false, errors.New("offline") }},
		{name: "candidate discovery disabled", checker: matchCheckerStub(false), changeOwner: func(p *dto.Profile) { p.Privacy.DiscoveryEnabled = false }, wantErr: profileerrors.ErrProfileNotFound},
		{name: "candidate incomplete", checker: matchCheckerStub(false), changeOwner: func(p *dto.Profile) { p.Photos = nil }, wantErr: profileerrors.ErrProfileNotFound},
		{name: "viewer discovery disabled", checker: matchCheckerStub(false), changeViewer: func(p *dto.Profile) { p.Privacy.DiscoveryEnabled = false }, wantErr: profileerrors.ErrProfileNotFound},
		{name: "viewer incomplete", checker: matchCheckerStub(false), changeViewer: func(p *dto.Profile) { p.Description = nil }, wantErr: profileerrors.ErrProfileNotFound},
		{name: "viewer missing", checker: matchCheckerStub(false), viewerErr: profileerrors.ErrProfileNotFound, wantErr: profileerrors.ErrProfileNotFound},
	} {
		t.Run(tt.name, func(t *testing.T) {
			owner, viewer := complete("owner"), complete("viewer")
			if tt.changeOwner != nil {
				tt.changeOwner(&owner)
			}
			if tt.changeViewer != nil {
				tt.changeViewer(&viewer)
			}
			svc := NewServiceWithMatchChecker(discoveryProfileReader{
				profileReaderStub: profileReaderStub{profile: owner}, viewer: viewer, viewerErr: tt.viewerErr,
			}, tt.checker)
			got, err := svc.GetPublicProfile(t.Context(), "viewer", "owner")
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			if got.UserID != "owner" || got.Bio == nil || *got.Bio != "Public bio" || len(got.Photos) != 1 || len(got.Tags) != 2 || len(got.Goals) != 1 {
				t.Fatalf("missing discovery profile data: %+v", got)
			}
			if got.Telegram != nil || got.PortfolioURL != nil || got.ResumeURL != nil || got.AcademicGroup != "" {
				t.Fatalf("private data exposed before match: %+v", got)
			}
		})
	}
}
