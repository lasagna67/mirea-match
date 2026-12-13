package profile

import (
	"context"
	"time"

	profilev1 "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const profileRPCTimeout = 3 * time.Second

type grpcProfile struct {
	client profilev1.ProfileServiceClient
}

func NewGRPCHandler(client profilev1.ProfileServiceClient) Handler {
	backend := grpcProfile{client: client}
	return Handler{Profile: backend, Catalog: backend, Avatar: backend, Resume: backend, Photos: backend}
}

func (b grpcProfile) GetOwnProfile(ctx context.Context, userID string) (OwnProfile, error) {
	ctx, cancel := context.WithTimeout(ctx, profileRPCTimeout)
	defer cancel()
	response, err := b.client.GetOwnProfile(ctx, &profilev1.GetOwnProfileRequest{UserId: userID})
	if err != nil {
		return OwnProfile{}, err
	}
	return fromGRPCOwnProfile(response.GetProfile())
}

func (b grpcProfile) GetPublicProfile(ctx context.Context, viewerID, profileUserID string) (PublicProfile, error) {
	ctx, cancel := context.WithTimeout(ctx, profileRPCTimeout)
	defer cancel()
	response, err := b.client.GetPublicProfile(ctx, &profilev1.GetPublicProfileRequest{
		ViewerId: viewerID, ProfileUserId: profileUserID,
	})
	if err != nil {
		return PublicProfile{}, err
	}
	item := response.GetProfile()
	if item == nil {
		return PublicProfile{}, status.Error(codes.Internal, "Profile returned no public profile")
	}
	tags, err := fromGRPCCatalogTerms(item.GetTags())
	if err != nil {
		return PublicProfile{}, err
	}
	goals, err := fromGRPCCatalogTerms(item.GetGoals())
	if err != nil {
		return PublicProfile{}, err
	}
	photos, err := fromGRPCPhotos(item.GetPhotos())
	if err != nil {
		return PublicProfile{}, err
	}
	return PublicProfile{
		UserID: item.GetUserId(), DisplayName: item.GetDisplayName(), AvatarURL: item.AvatarUrl, ResumeURL: item.ResumeUrl,
		UniversityVerified: item.UniversityVerified, Institute: item.GetInstitute(), Course: int(item.GetCourse()),
		AcademicGroup: item.GetAcademicGroup(), Bio: item.Bio, Tags: tags, Goals: goals,
		InterestedEventIDs: item.GetInterestedEventIds(),
		Telegram:           item.Telegram, PortfolioURL: item.PortfolioUrl,
		Photos: photos,
	}, nil
}

func (b grpcProfile) ReplaceOwnProfile(ctx context.Context, userID string, changes Changes) (OwnProfile, bool, error) {
	ctx, cancel := context.WithTimeout(ctx, profileRPCTimeout)
	defer cancel()
	response, err := b.client.ReplaceOwnProfile(ctx, &profilev1.ReplaceOwnProfileRequest{
		UserId: userID, Changes: toGRPCChanges(changes),
	})
	if err != nil {
		return OwnProfile{}, false, err
	}
	result, err := fromGRPCOwnProfile(response.GetProfile())
	return result, response.GetCreated(), err
}

func (b grpcProfile) UpdateOwnProfile(ctx context.Context, userID string, changes Changes) (OwnProfile, error) {
	ctx, cancel := context.WithTimeout(ctx, profileRPCTimeout)
	defer cancel()
	response, err := b.client.UpdateOwnProfile(ctx, &profilev1.UpdateOwnProfileRequest{
		UserId: userID, Changes: toGRPCChanges(changes),
	})
	if err != nil {
		return OwnProfile{}, err
	}
	return fromGRPCOwnProfile(response.GetProfile())
}

func (b grpcProfile) UpdatePrivacy(ctx context.Context, userID string, changes PrivacyChanges) (Privacy, error) {
	ctx, cancel := context.WithTimeout(ctx, profileRPCTimeout)
	defer cancel()
	response, err := b.client.UpdatePrivacy(ctx, &profilev1.UpdatePrivacyRequest{
		UserId: userID,
		Changes: &profilev1.PrivacyChanges{
			DiscoveryEnabled: changes.DiscoveryEnabled, ShowAcademicGroup: changes.ShowAcademicGroup,
			ProfileAccess: changes.ProfileAccess,
		},
	})
	if err != nil {
		return Privacy{}, err
	}
	return fromGRPCPrivacy(response.GetPrivacy())
}

func toGRPCChanges(changes Changes) *profilev1.ProfileChanges {
	result := &profilev1.ProfileChanges{
		Bio:    changes.Bio,
		TagIds: toGRPCIDs(changes.TagIDs), GoalIds: toGRPCIDs(changes.GoalIDs),
		InterestedEventIds: toGRPCIDs(changes.InterestedEventIDs),
	}
	if changes.TelegramPresent {
		result.Telegram = &profilev1.ContactChange{Value: changes.Telegram}
	}
	if changes.PortfolioPresent {
		result.PortfolioUrl = &profilev1.ContactChange{Value: changes.PortfolioURL}
	}
	return result
}

func toGRPCIDs(ids *[]string) *profilev1.IdList {
	if ids == nil {
		return nil
	}
	return &profilev1.IdList{Ids: *ids}
}

func fromGRPCOwnProfile(item *profilev1.OwnProfile) (OwnProfile, error) {
	if item == nil {
		return OwnProfile{}, status.Error(codes.Internal, "Profile returned no own profile")
	}
	privacy, err := fromGRPCPrivacy(item.GetPrivacy())
	if err != nil {
		return OwnProfile{}, err
	}
	photos, err := fromGRPCPhotos(item.GetPhotos())
	if err != nil {
		return OwnProfile{}, err
	}
	return OwnProfile{
		UserID: item.GetUserId(), FirstName: item.GetFirstName(), LastName: item.GetLastName(),
		Institute: item.GetInstitute(), Course: int(item.GetCourse()), AcademicGroup: item.GetAcademicGroup(),
		Bio: item.Bio, TagIDs: item.GetTagIds(), GoalIDs: item.GetGoalIds(),
		Telegram: item.Telegram, PortfolioURL: item.PortfolioUrl,
		InterestedEventIDs: item.GetInterestedEventIds(), AvatarURL: item.AvatarUrl, ResumeURL: item.ResumeUrl,
		State: item.GetState(), UniversityManagedFields: item.GetUniversityManagedFields(), Privacy: privacy,
		Photos: photos,
	}, nil
}

func fromGRPCPrivacy(privacy *profilev1.Privacy) (Privacy, error) {
	if privacy == nil {
		return Privacy{}, status.Error(codes.Internal, "Profile returned no privacy settings")
	}
	return Privacy{
		DiscoveryEnabled: privacy.GetDiscoveryEnabled(), ShowAcademicGroup: privacy.GetShowAcademicGroup(),
		ProfileAccess: privacy.GetProfileAccess(),
	}, nil
}
