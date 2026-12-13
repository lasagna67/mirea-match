package domain

import "strings"

const MatchConfirmed = "MATCH_CONFIRMED"

type MatchEvent struct {
	MatchID      string `json:"match_id"`
	FirstUserID  string `json:"first_user_id"`
	SecondUserID string `json:"second_user_id"`
}

func (m MatchEvent) Valid() bool {
	return ValidID(m.MatchID) && ValidID(m.FirstUserID) && ValidID(m.SecondUserID) &&
		!strings.EqualFold(m.FirstUserID, m.SecondUserID)
}
