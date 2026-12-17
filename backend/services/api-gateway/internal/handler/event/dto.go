package event

import "time"

type ListQuery struct {
	UserID   string
	Relation string
	TagIDs   []string
	DateFrom string
	DateTo   string
	Cursor   string
	Limit    int
}

type Page struct {
	Items      []Card  `json:"items"`
	NextCursor *string `json:"nextCursor"`
}

type Card struct {
	EventID        string        `json:"eventId"`
	Title          string        `json:"title"`
	Summary        string        `json:"summary,omitempty"`
	Date           string        `json:"date"`
	Organizer      UserPreview   `json:"organizer"`
	MemberCount    int           `json:"memberCount"`
	MemberPreviews []UserPreview `json:"memberPreviews,omitempty"`
	Joined         bool          `json:"joined"`
	Tags           []Tag         `json:"tags,omitempty"`
}

type UserPreview struct {
	UserID             string  `json:"userId"`
	DisplayName        string  `json:"displayName"`
	AvatarURL          *string `json:"avatarUrl"`
	UniversityVerified *bool   `json:"universityVerified,omitempty"`
}

type Tag struct {
	ID      string  `json:"id"`
	Title   string  `json:"title"`
	Scope   string  `json:"scope"`
	EventID *string `json:"eventId,omitempty"`
	Origin  *string `json:"origin,omitempty"`
}

type Detail struct {
	Card
	Description string `json:"description"`
	Rejected    bool   `json:"rejected,omitempty"`
}

type MemberPage struct {
	Items      []Member `json:"items"`
	NextCursor *string  `json:"nextCursor"`
}

type Member struct {
	User     UserPreview `json:"user"`
	JoinedAt time.Time   `json:"joinedAt"`
}

type CreateInput struct {
	Title          string
	Description    string
	Date           string
	TagIDs         *[]string
	IdempotencyKey *string
}

type UpdateInput struct {
	Title       *string   `json:"title"`
	Description *string   `json:"description"`
	Date        *string   `json:"date"`
	TagIDs      *[]string `json:"tagIds"`
}
