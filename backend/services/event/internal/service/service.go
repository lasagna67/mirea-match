package service

import "context"

type MemberProfiles interface {
	// VisibleProfiles returns only the public projections this viewer may see.
	VisibleProfiles(ctx context.Context, viewerID string, userIDs []string) (map[string]PublicProfile, error)
}

type Service struct {
	events        Repository
	profiles      MemberProfiles
	organizerName func(context.Context, string) (string, error)
}

func New(events Repository, profiles MemberProfiles, organizerName func(context.Context, string) (string, error)) *Service {
	return &Service{events: events, profiles: profiles, organizerName: organizerName}
}
