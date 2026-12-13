package handler

import (
	"github.com/jackc/pgx/v5/pgtype"
	pb "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"github.com/lasagna67/mirea-match/backend/services/profile/internal/dto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func fromProfileChanges(input *pb.ProfileChanges) (dto.Changes, error) {
	if input == nil {
		return dto.Changes{}, status.Error(codes.InvalidArgument, "profile changes are required")
	}

	tags, err := fromIDList(input.TagIds, "tag_ids")
	if err != nil {
		return dto.Changes{}, err
	}
	goals, err := fromIDList(input.GoalIds, "goal_ids")
	if err != nil {
		return dto.Changes{}, err
	}
	const maxInterestedEventIDs = 50
	if len(input.InterestedEventIds.GetIds()) > maxInterestedEventIDs {
		return dto.Changes{}, status.Errorf(codes.InvalidArgument, "interested_event_ids can contain at most %d IDs", maxInterestedEventIDs)
	}
	events, err := fromIDList(input.InterestedEventIds, "interested_event_ids")
	if err != nil {
		return dto.Changes{}, err
	}

	var course *int
	if input.Course != nil {
		value := int(*input.Course)
		if value < 1 || value > 6 {
			return dto.Changes{}, status.Error(codes.InvalidArgument, "course must be between 1 and 6")
		}
		course = &value
	}
	return dto.Changes{
		FirstName:          input.FirstName,
		LastName:           input.LastName,
		Institute:          input.Institute,
		Course:             course,
		AcademicGroup:      input.AcademicGroup,
		Bio:                input.Bio,
		TagIDs:             tags,
		GoalIDs:            goals,
		InterestedEventIDs: events,
		Telegram:           fromContactChange(input.Telegram),
		PortfolioURL:       fromContactChange(input.PortfolioUrl),
	}, nil
}

func fromContactChange(input *pb.ContactChange) *dto.ContactChange {
	if input == nil {
		return nil
	}
	return &dto.ContactChange{Value: input.Value}
}

func fromIDList(input *pb.IdList, field string) (*[]string, error) {
	if input == nil {
		return nil, nil
	}
	ids := input.GetIds()
	seen := make(map[[16]byte]struct{}, len(ids))
	for _, id := range ids {
		var parsed pgtype.UUID
		if err := parsed.Scan(id); err != nil {
			return nil, status.Errorf(codes.InvalidArgument, "%s must contain UUIDs", field)
		}
		if _, exists := seen[parsed.Bytes]; exists {
			return nil, status.Errorf(codes.InvalidArgument, "%s must contain unique IDs", field)
		}
		seen[parsed.Bytes] = struct{}{}
	}
	// A present empty list still needs a non-nil pointer to clear stored IDs.
	return &ids, nil
}

func validUUID(id string) bool {
	var parsed pgtype.UUID
	return parsed.Scan(id) == nil
}

func fromCatalogKind(kind pb.CatalogKind) (dto.CatalogKind, error) {
	switch kind {
	case pb.CatalogKind_CATALOG_KIND_TAGS:
		return dto.CatalogTags, nil
	case pb.CatalogKind_CATALOG_KIND_GOALS:
		return dto.CatalogGoals, nil
	default:
		return "", status.Error(codes.InvalidArgument, "catalog kind must be tags or goals")
	}
}

func toOwnProfile(profile dto.OwnProfile) *pb.OwnProfile {
	return &pb.OwnProfile{
		UserId:                  profile.UserID,
		FirstName:               profile.FirstName,
		LastName:                profile.LastName,
		Institute:               profile.Institute,
		Course:                  int32(profile.Course),
		AcademicGroup:           profile.AcademicGroup,
		Bio:                     profile.Bio,
		Telegram:                profile.Telegram,
		PortfolioUrl:            profile.PortfolioURL,
		TagIds:                  profile.TagIDs,
		GoalIds:                 profile.GoalIDs,
		InterestedEventIds:      profile.InterestedEventIDs,
		AvatarUrl:               profile.AvatarURL,
		Photos:                  toPhotos(profile.Photos),
		ResumeUrl:               profile.ResumeURL,
		State:                   profile.State,
		Privacy:                 toPrivacy(profile.Privacy),
		UniversityManagedFields: profile.UniversityManagedFields,
	}
}

func toPrivacy(privacy dto.Privacy) *pb.Privacy {
	return &pb.Privacy{
		DiscoveryEnabled:  privacy.DiscoveryEnabled,
		ShowAcademicGroup: privacy.ShowAcademicGroup,
		ProfileAccess:     privacy.ProfileAccess,
	}
}

func toPublicProfile(profile dto.PublicProfile) *pb.PublicProfile {
	return &pb.PublicProfile{
		UserId:             profile.UserID,
		DisplayName:        profile.DisplayName,
		AvatarUrl:          profile.AvatarURL,
		Photos:             toPhotos(profile.Photos),
		ResumeUrl:          profile.ResumeURL,
		UniversityVerified: profile.UniversityVerified,
		Institute:          profile.Institute,
		Course:             int32(profile.Course),
		AcademicGroup:      profile.AcademicGroup,
		Bio:                profile.Bio,
		Telegram:           profile.Telegram,
		PortfolioUrl:       profile.PortfolioURL,
		Tags:               toCatalogTerms(profile.Tags),
		Goals:              toCatalogTerms(profile.Goals),
		InterestedEventIds: profile.InterestedEventIDs,
	}
}

func toPhotos(photos []dto.PhotoView) []*pb.ProfilePhoto {
	out := make([]*pb.ProfilePhoto, len(photos))
	for i, photo := range photos {
		out[i] = &pb.ProfilePhoto{Id: photo.ID, Position: int32(photo.Position), Url: photo.URL}
	}
	return out
}

func toCatalogTerms(terms []dto.CatalogTerm) []*pb.CatalogTerm {
	out := make([]*pb.CatalogTerm, len(terms))
	for i, term := range terms {
		out[i] = toCatalogTerm(term)
	}
	return out
}

func toCatalogTerm(term dto.CatalogTerm) *pb.CatalogTerm {
	out := &pb.CatalogTerm{
		Id:      term.ID,
		Title:   term.Title,
		Scope:   term.Scope,
		Origin:  term.Origin,
		TagType: string(term.TagType),
	}
	if term.EventID != "" {
		out.EventId = &term.EventID
	}
	return out
}
