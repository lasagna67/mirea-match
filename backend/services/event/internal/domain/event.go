package domain

import "time"

type EventCard struct {
	ID          string
	Title       string
	Summary     string
	Date        string
	AuthorID    string
	AuthorName  string
	MemberCount int32
	Joined      bool
}

type EventDetail struct {
	EventCard
	Description string
}

type MemberRecord struct {
	ID       string
	UserID   string
	JoinedAt time.Time
}

type EventDraft struct {
	Title       string
	Description string
	Date        string
}

func (d EventDraft) Validate(tagIDs []string) error {
	return validateChanges(&d.Title, &d.Description, &d.Date, tagIDs)
}

type EventChanges struct {
	Title       *string
	Description *string
	Date        *string
	TagsPresent bool
}

func (c EventChanges) Validate(tagIDs []string) error {
	if c.Title == nil && c.Description == nil && c.Date == nil && !c.TagsPresent {
		return ErrInvalidQuery
	}
	return validateChanges(c.Title, c.Description, c.Date, tagIDs)
}
