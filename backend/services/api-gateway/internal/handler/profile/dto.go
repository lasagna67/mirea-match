package profile

import "github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpdto"

type OwnProfile struct {
	UserID                  string   `json:"userId"`
	FirstName               string   `json:"firstName,omitempty"`
	LastName                string   `json:"lastName,omitempty"`
	Institute               string   `json:"institute,omitempty"`
	Course                  int      `json:"course,omitempty"`
	AcademicGroup           string   `json:"academicGroup,omitempty"`
	Bio                     *string  `json:"bio,omitempty"`
	Telegram                *string  `json:"telegram"`
	PortfolioURL            *string  `json:"portfolioUrl"`
	TagIDs                  []string `json:"tagIds,omitempty"`
	GoalIDs                 []string `json:"goalIds,omitempty"`
	InterestedEventIDs      []string `json:"interestedEventIds,omitempty"`
	AvatarURL               *string  `json:"avatarUrl"`
	Photos                  []Photo  `json:"photos"`
	ResumeURL               *string  `json:"resumeUrl"`
	State                   string   `json:"state"`
	Privacy                 Privacy  `json:"privacy"`
	UniversityManagedFields []string `json:"universityManagedFields"`
}

type Privacy struct {
	DiscoveryEnabled  bool   `json:"discoveryEnabled"`
	ShowAcademicGroup bool   `json:"showAcademicGroup"`
	ProfileAccess     string `json:"profileAccess,omitempty"`
}

type PublicProfile struct {
	UserID             string        `json:"userId"`
	DisplayName        string        `json:"displayName"`
	AvatarURL          *string       `json:"avatarUrl"`
	ResumeURL          *string       `json:"resumeUrl,omitempty"`
	Photos             []Photo       `json:"photos"`
	UniversityVerified *bool         `json:"universityVerified,omitempty"`
	Institute          string        `json:"institute,omitempty"`
	Course             int           `json:"course,omitempty"`
	AcademicGroup      string        `json:"academicGroup,omitempty"`
	Bio                *string       `json:"bio,omitempty"`
	Telegram           *string       `json:"telegram,omitempty"`
	PortfolioURL       *string       `json:"portfolioUrl,omitempty"`
	Tags               []CatalogTerm `json:"tags"`
	Goals              []CatalogTerm `json:"goals"`
	InterestedEventIDs []string      `json:"interestedEventIds,omitempty"`
}

type Photo struct {
	ID       string `json:"id"`
	URL      string `json:"url"`
	Position int    `json:"position"`
}

type CatalogTerm = httpdto.CatalogTerm

type Changes struct {
	Bio                *string   `json:"bio"`
	Telegram           *string   `json:"telegram"`
	PortfolioURL       *string   `json:"portfolioUrl"`
	TelegramPresent    bool      `json:"-"`
	PortfolioPresent   bool      `json:"-"`
	TagIDs             *[]string `json:"tagIds"`
	GoalIDs            *[]string `json:"goalIds"`
	InterestedEventIDs *[]string `json:"interestedEventIds"`
}

type PrivacyChanges struct {
	DiscoveryEnabled  *bool   `json:"discoveryEnabled"`
	ShowAcademicGroup *bool   `json:"showAcademicGroup"`
	ProfileAccess     *string `json:"profileAccess"`
}

type AvatarUploadURL struct {
	UploadURL string `json:"uploadUrl"`
	ObjectKey string `json:"objectKey"`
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
	Type    string
}

type CatalogPage struct {
	Items      []CatalogTerm `json:"items"`
	NextCursor *string       `json:"nextCursor"`
}

type CatalogTermInput struct {
	Title   string  `json:"title"`
	Scope   string  `json:"scope"`
	EventID *string `json:"eventId"`
	Type    *string `json:"type"`
}
