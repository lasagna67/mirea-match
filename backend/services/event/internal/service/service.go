package service

import "context"

type MemberProfiles interface {
	// VisibleProfiles returns only the public projections this viewer may see.
	VisibleProfiles(ctx context.Context, viewerID string, userIDs []string) (map[string]PublicProfile, error)
}

type Service struct {
	events   Repository
	profiles MemberProfiles
}

func New(events Repository, profiles MemberProfiles) *Service {
	return &Service{events: events, profiles: profiles}
}
