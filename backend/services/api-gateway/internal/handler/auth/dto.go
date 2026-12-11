package auth

type Account struct {
	UserID       string   `json:"userId"`
	Email        string   `json:"email"`
	Roles        []string `json:"roles"`
	ProfileState string   `json:"profileState"`
}

type SessionInfo struct {
	Account         Account `json:"account"`
	CSRFToken       string  `json:"csrfToken"`
	AccessExpiresIn int     `json:"accessExpiresIn"`
	DisplayName     string  `json:"-"`
}

type IssuedSession struct {
	Info             SessionInfo
	AccessToken      string
	RefreshToken     string
	RefreshExpiresIn int
}
