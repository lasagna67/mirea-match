package httpdto

// CatalogTerm is the public OpenAPI representation shared by Profile and Match.
type CatalogTerm struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Scope   string `json:"scope"`
	EventID string `json:"eventId,omitempty"`
	Origin  string `json:"origin,omitempty"`
	Type    string `json:"type,omitempty"`
}
