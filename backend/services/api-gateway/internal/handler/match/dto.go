package match

import (
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpdto"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"time"
)

type Pagination = httpinput.Pagination

type Page struct {
	Items      []Match `json:"items"`
	NextCursor *string `json:"nextCursor"`
}

type Match struct {
	MatchID     string      `json:"matchId"`
	Participant UserPreview `json:"participant"`
	Status      string      `json:"status"`
	ChatStatus  string      `json:"chatStatus"`
	ChatID      *string     `json:"chatId"`
	MatchedAt   time.Time   `json:"matchedAt"`
}

type UserPreview = httpdto.UserPreview

type DiscoveryQuery struct {
	Mode       string
	Institutes []string
	Courses    []int
	TagIDs     []string
	GoalIDs    []string
	EventID    string
	Pagination Pagination
}

type DiscoveryPage struct {
	Items      []ProfileCard `json:"items"`
	NextCursor *string       `json:"nextCursor"`
}

type ProfileCard struct {
	UserPreview
	Institute     string                `json:"institute,omitempty"`
	Course        int                   `json:"course,omitempty"`
	Bio           *string               `json:"bio,omitempty"`
	Tags          []httpdto.CatalogTerm `json:"tags"`
	Goals         []httpdto.CatalogTerm `json:"goals"`
	SharedTagIDs  []string              `json:"sharedTagIds,omitempty"`
	SharedGoalIDs []string              `json:"sharedGoalIds,omitempty"`
}

type IncomingLike struct {
	Sender    UserPreview `json:"sender"`
	CreatedAt time.Time   `json:"createdAt"`
}

type IncomingLikePage struct {
	Items      []IncomingLike `json:"items"`
	NextCursor *string        `json:"nextCursor"`
}

type SwipeResult struct {
	TargetUserID string `json:"targetUserId"`
	Decision     string `json:"decision"`
	Match        *Match `json:"match"`
}
