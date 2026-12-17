package domain

type Tag struct {
	ID      string
	Title   string
	Scope   string
	EventID *string
	Origin  string
}

type EventCard struct {
	TagIDs      []string
	Tags        []Tag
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
	Rejected    bool
}

type EventDraft struct {
	Title       string
	Description string
	Date        string
	TagIDs      []string
}

func (d EventDraft) Validate() error {
	return validateChanges(&d.Title, &d.Description, &d.Date, d.TagIDs)
}

type EventChanges struct {
	Title       *string
	Description *string
	Date        *string
	TagIDs      []string // nil omits the field; an empty slice explicitly clears it.
}

func (c EventChanges) Validate() error {
	if c.Title == nil && c.Description == nil && c.Date == nil && c.TagIDs == nil {
		return ErrInvalidRequest
	}
	return validateChanges(c.Title, c.Description, c.Date, c.TagIDs)
}
