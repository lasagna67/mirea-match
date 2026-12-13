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
	Telegram           *string
	PortfolioURL       *string
	AvatarLink         *string
	Photos             []ProfilePhoto
	ResumeLink         *string
	TagIDs             []string
	GlobalTagTypes     []TagType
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
	Telegram                *string
	PortfolioURL            *string
	TagIDs                  []string
	GoalIDs                 []string
	InterestedEventIDs      []string
	AvatarURL               *string
	Photos                  []PhotoView
	ResumeURL               *string
	State                   string
	Privacy                 Privacy
	UniversityManagedFields []string
}

type ProfilePhoto struct {
	ID        string
	Position  int
	ImageLink string
}

type PhotoView struct {
	ID       string
	Position int
	URL      string
}

type Privacy struct {
	DiscoveryEnabled  bool
	ShowAcademicGroup bool
	ProfileAccess     string
}

type PublicProfile struct {
	UserID             string
	DisplayName        string
	AvatarURL          *string
	Photos             []PhotoView
	ResumeURL          *string
	UniversityVerified *bool
	Institute          string
	Course             int
	AcademicGroup      string
	Bio                *string
	Telegram           *string
	PortfolioURL       *string
	Tags               []CatalogTerm
	Goals              []CatalogTerm
	InterestedEventIDs []string
}

type PublicProfilePreview struct {
	UserID      string
	DisplayName string
	AvatarURL   *string
}

// CatalogTerm represents an entry in the tag or goal catalog.
type CatalogTerm struct {
	ID      string
	Title   string
	TagType TagType

	// Scope is GLOBAL when EventID is empty and EVENT otherwise.
	Scope string
	// EventID is the event UUID, or empty for a global entry.
	EventID string
	// Origin is SYSTEM for system entries or USER for user-created entries.
	Origin string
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
	Telegram           *ContactChange
	PortfolioURL       *ContactChange
}

// ContactChange with a nil value clears the contact.
type ContactChange struct {
	Value *string
}

type PrivacyChanges struct {
	DiscoveryEnabled  *bool
	ShowAcademicGroup *bool
	ProfileAccess     *string
}

type CatalogKind string

const (
	CatalogTags  CatalogKind = "tags"
	CatalogGoals CatalogKind = "goals"
)

type TagType string

const (
	TagInterest TagType = "INTEREST"
	TagSkill    TagType = "SKILL"
)

type CatalogQuery struct {
	Query   string
	EventID string
	Cursor  string
	Limit   int
	TagType TagType
}

type CatalogPage struct {
	Items      []CatalogTerm
	NextCursor *string
}

type CatalogTermInput struct {
	Title   string
	Scope   string
	EventID *string
	TagType TagType
}
