package domain

type PushSubscription struct {
	ID       string
	UserID   string
	Endpoint string
	Keys     PushSubscriptionKeys
}

// Validate allows an empty ID for a subscription that has not been stored yet.
func (s PushSubscription) Validate() error {
	switch {
	case s.ID != "" && !ValidID(s.ID):
		return ValidationError{Field: "subscriptionId"}
	case !ValidID(s.UserID):
		return ValidationError{Field: "userId"}
	case !validPushEndpoint(s.Endpoint):
		return ValidationError{Field: "endpoint"}
	default:
		return s.Keys.Validate()
	}
}

type PushSubscriptionKeys struct {
	P256DH string
	Auth   string
}

func (k PushSubscriptionKeys) Validate() error {
	switch {
	case !validBase64URL(k.P256DH):
		return ValidationError{Field: "keys.p256dh"}
	case !validBase64URL(k.Auth):
		return ValidationError{Field: "keys.auth"}
	default:
		return nil
	}
}
