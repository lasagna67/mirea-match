package dto

import "time"

type Profile struct {
	ID                 string
	UserID             string
	FirstName          string
	LastName           string
	AcademicGroup      *string
	Course             *int
	Institute          *string
	Description        *string
	AvatarLink         *string
	TagIDs             []string
	GoalIDs            []string
	InterestedEventIDs []string
	Privacy            Privacy
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

type OwnProfile struct {
	UserID                  string
	FirstName               string
	LastName                string
	Institute               string
	Course                  int
	AcademicGroup           string
	Bio                     *string
	TagIDs                  []string
	GoalIDs                 []string
	InterestedEventIDs      []string
	AvatarURL               *string
	State                   string
	Privacy                 Privacy
	UniversityManagedFields []string
}

type Privacy struct {
	DiscoveryEnabled  bool
	ShowAcademicGroup bool
	ProfileAccess     string
	DiscoveryPaused   *bool
}

type PublicProfile struct {
	UserID             string
	DisplayName        string
	AvatarURL          *string
	UniversityVerified *bool
	Institute          string
	Course             int
	AcademicGroup      string
	Bio                *string
	Tags               []CatalogTerm
	Goals              []CatalogTerm
}

type CatalogTerm struct {
	ID      string
	Title   string
	Scope   string
	EventID string
	Origin  string
}

// Changes preserves the difference between an omitted field and an empty value.
type Changes struct {
	FirstName          *string
	LastName           *string
	Institute          *string
	Course             *int
	AcademicGroup      *string
	Bio                *string
	TagIDs             *[]string
	GoalIDs            *[]string
	InterestedEventIDs *[]string
}

type PrivacyChanges struct {
	DiscoveryEnabled  *bool
	ShowAcademicGroup *bool
	ProfileAccess     *string
	DiscoveryPaused   *bool
}

type AvatarUpload struct {
	Data        []byte
	ContentType string
}

type CatalogKind string

const (
	CatalogTags  CatalogKind = "tags"
	CatalogGoals CatalogKind = "goals"
)

type CatalogQuery struct {
	Query   string
	EventID string
	Cursor  string
	Limit   int
}

type CatalogPage struct {
	Items      []CatalogTerm
	NextCursor *string
}

type CatalogTermInput struct {
	Title   string
	Scope   string
	EventID *string
}
