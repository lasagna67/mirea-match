package webpush

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
)

type Sender struct {
	key             *ecdsa.PrivateKey
	public, subject string
	client          *http.Client
}

func New(public, private, subject string) (*Sender, error) {
	raw, err := decode(private)
	if err != nil {
		return nil, errors.New("invalid VAPID private key encoding")
	}
	key, err := ecdsa.ParseRawPrivateKey(elliptic.P256(), raw)
	if err != nil {
		return nil, errors.New("invalid VAPID private key")
	}
	pub, err := key.PublicKey.Bytes()
	if err != nil || base64.RawURLEncoding.EncodeToString(pub) != strings.TrimRight(public, "=") {
		return nil, errors.New("VAPID key pair mismatch")
	}
	contact, err := url.Parse(subject)
	if err != nil || !(contact.Scheme == "mailto" && strings.Contains(contact.Opaque, "@") || contact.Scheme == "https" && contact.Hostname() != "") {
		return nil, errors.New("VAPID subject must be a mailto or HTTPS URI")
	}
	return &Sender{key: key, public: strings.TrimRight(public, "="), subject: subject, client: &http.Client{
		Timeout:       10 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}, nil
}

// RFC 8292 uses a raw ES256 signature with a JWT scoped to the endpoint origin.
func (s *Sender) authorization(origin string) (string, error) {
	encode := base64.RawURLEncoding.EncodeToString
	claims, err := json.Marshal(map[string]any{"aud": origin, "sub": s.subject, "exp": time.Now().Add(12 * time.Hour).Unix()})
	if err != nil {
		return "", err
	}
	token := encode([]byte(`{"typ":"JWT","alg":"ES256"}`)) + "." + encode(claims)
	digest := sha256.Sum256([]byte(token))
	r, v, err := ecdsa.Sign(rand.Reader, s.key, digest[:])
	if err != nil {
		return "", err
	}
	signature := make([]byte, 64)
	r.FillBytes(signature[:32])
	v.FillBytes(signature[32:])
	return "vapid t=" + token + "." + encode(signature) + ", k=" + s.public, nil
}

// Subscription URLs are supplied by users. Restrict outbound requests to push providers.
func allowedEndpoint(u *url.URL) bool {
	if u.Scheme != "https" || u.User != nil || u.Fragment != "" || (u.Port() != "" && u.Port() != "443") {
		return false
	}
	host := strings.ToLower(u.Hostname())
	switch host {
	case "fcm.googleapis.com", "updates.push.services.mozilla.com", "web.push.apple.com", "notify.windows.com":
		return true
	}
	return strings.HasSuffix(host, ".notify.windows.com") || strings.HasSuffix(host, ".push.apple.com")
}

func (s *Sender) Send(ctx context.Context, sub domain.PushSubscription, message domain.PushMessage) (int, time.Duration, error) {
	u, err := url.Parse(sub.Endpoint)
	if err != nil || !allowedEndpoint(u) {
		return 0, 0, domain.ErrInvalidPush
	}
	data, err := json.Marshal(message)
	if err != nil {
		return 0, 0, domain.ErrInvalidPush
	}
	body, err := encrypt(sub.Keys, data)
	if err != nil {
		return 0, 0, domain.ErrInvalidPush
	}
	auth, err := s.authorization("https://" + strings.ToLower(u.Hostname()))
	if err != nil {
		return 0, 0, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, sub.Endpoint, bytes.NewReader(body))
	if err != nil {
		return 0, 0, domain.ErrInvalidPush
	}
	req.Header.Set("Authorization", auth)
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("Content-Encoding", "aes128gcm")
	req.Header.Set("TTL", "3600")
	resp, err := s.client.Do(req)
	if err != nil {
		return 0, 0, errors.New("push transport failed")
	}
	defer resp.Body.Close()
	var delay time.Duration
	value := resp.Header.Get("Retry-After")
	if seconds, err := strconv.ParseUint(value, 10, 32); err == nil {
		delay = time.Duration(seconds) * time.Second
	} else if date, err := http.ParseTime(value); err == nil {
		delay = time.Until(date)
	}
	return resp.StatusCode, delay, nil
}
