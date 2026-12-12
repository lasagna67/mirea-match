package domain

import "time"

type Membership struct {
	ID       string
	UserID   string
	JoinedAt time.Time
}
