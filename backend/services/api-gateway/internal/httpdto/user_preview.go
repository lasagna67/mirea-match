package httpdto

// UserPreview is the public OpenAPI projection used for dialog participants.
type UserPreview struct {
	UserID             string  `json:"userId"`
	DisplayName        string  `json:"displayName"`
	AvatarURL          *string `json:"avatarUrl"`
	UniversityVerified *bool   `json:"universityVerified,omitempty"`
}
