package service

type Service struct {
	events   Repository
	profiles ProfileProvider
}

func New(events Repository, profiles ProfileProvider) *Service {
	return &Service{events: events, profiles: profiles}
}
