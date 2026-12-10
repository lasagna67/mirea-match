package profile

type OwnProfile struct {
	UserID                  string   `json:"userId"`
	FirstName               string   `json:"firstName,omitempty"`
	LastName                string   `json:"lastName,omitempty"`
	Institute               string   `json:"institute,omitempty"`
	Course                  int      `json:"course,omitempty"`
	AcademicGroup           string   `json:"academicGroup,omitempty"`
	Bio                     *string  `json:"bio,omitempty"`
	TagIDs                  []string `json:"tagIds,omitempty"`
	GoalIDs                 []string `json:"goalIds,omitempty"`
	InterestedEventIDs      []string `json:"interestedEventIds,omitempty"`
	AvatarURL               *string  `json:"avatarUrl"`
	State                   string   `json:"state"`
	Privacy                 Privacy  `json:"privacy"`
	UniversityManagedFields []string `json:"universityManagedFields,omitempty"`
}

type Privacy struct {
	DiscoveryEnabled  bool   `json:"discoveryEnabled"`
	ShowAcademicGroup bool   `json:"showAcademicGroup"`
	ProfileAccess     string `json:"profileAccess,omitempty"`
	DiscoveryPaused   *bool  `json:"discoveryPaused,omitempty"`
}

type PublicProfile struct {
	UserID             string        `json:"userId"`
	DisplayName        string        `json:"displayName"`
	AvatarURL          *string       `json:"avatarUrl"`
	UniversityVerified *bool         `json:"universityVerified,omitempty"`
	Institute          string        `json:"institute,omitempty"`
	Course             int           `json:"course,omitempty"`
	AcademicGroup      string        `json:"academicGroup,omitempty"`
	Bio                *string       `json:"bio,omitempty"`
	Tags               []CatalogTerm `json:"tags"`
	Goals              []CatalogTerm `json:"goals"`
}

type CatalogTerm struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Scope   string `json:"scope"`
	EventID string `json:"eventId,omitempty"`
	Origin  string `json:"origin,omitempty"`
}
