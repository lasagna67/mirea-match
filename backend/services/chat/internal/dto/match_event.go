package dto

type MatchEvent struct {
	MatchID      string `json:"match_id"`
	FirstUserID  string `json:"first_user_id"`
	SecondUserID string `json:"second_user_id"`
}
