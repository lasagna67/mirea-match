package webpush

import (
	"context"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"math/big"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
)

var testKeys = domain.PushSubscriptionKeys{
	Auth:   "BTBZMqHH6r4Tts7J_aSIgg",
	P256DH: "BCVxsr7N_eNgVRqvHtD0zTZsEc6-VV-JvLexhqUzORcxaOzi6-AYWXvTBHm4bjyPjs7Vd8pZGH6SRpkNtoIAiw4",
}

// Published test vector from RFC 8291 section 5.
func TestRFC8291(t *testing.T) {
	raw, _ := decode("yfWPiYE-n46HLnH0KqZOF1fJJU3MYrct3AELtAQ-oRw")
	key, err := ecdh.P256().NewPrivateKey(raw)
	if err != nil {
		t.Fatal(err)
	}
	const want = "DGv6ra1nlYgDCS1FRnbzlwAAEABBBP4z9KsN6nGRTbVYI_c7VJSPQTBtkgcy27ml" +
		"mlMoZIIgDll6e3vCYLocInmYWAmS6TlzAC8wEqKK6PBru3jl7A_yl95bQpu6cVPT" +
		"pK4Mqgkf1CXztLVBSt2Ks3oZwbuwXPXLWyouBWLVWGNWQexSgSxsj_Qulcy4a-fN"
	expected, _ := decode(want)
	got, err := seal(testKeys, []byte("When I grow up, I want to be a watermelon"), key, [16]byte(expected[:16]))
	if err != nil || base64.RawURLEncoding.EncodeToString(got) != want {
		t.Fatalf("RFC vector mismatch: %v", err)
	}
}

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestSignedPush(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pub, _ := key.PublicKey.Bytes()
	private, _ := key.Bytes()
	encode := base64.RawURLEncoding.EncodeToString
	sender, err := New(encode(pub), encode(private), "mailto:test@example.org")
	if err != nil {
		t.Fatal(err)
	}
	sender.client.Transport = transport(func(req *http.Request) (*http.Response, error) {
		auth := req.Header.Get("Authorization")
		token, public, ok := strings.Cut(strings.TrimPrefix(auth, "vapid t="), ", k=")
		parts := strings.Split(token, ".")
		if !ok || public != encode(pub) || len(parts) != 3 {
			t.Fatal("invalid VAPID authorization")
		}
		digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
		sig, err := decode(parts[2])
		if err != nil || len(sig) != 64 || !ecdsa.Verify(&key.PublicKey, digest[:], new(big.Int).SetBytes(sig[:32]), new(big.Int).SetBytes(sig[32:])) {
			t.Fatal("invalid signature")
		}
		claims, _ := decode(parts[1])
		var body struct {
			Aud, Sub string
			Exp      int64
		}
		if json.Unmarshal(claims, &body) != nil || body.Aud != "https://fcm.googleapis.com" || body.Sub != "mailto:test@example.org" || body.Exp <= time.Now().Unix() {
			t.Fatal("invalid claims")
		}
		data, _ := io.ReadAll(req.Body)
		if req.Method != "POST" || req.Header.Get("Content-Encoding") != "aes128gcm" || len(data) < 103 || strings.Contains(string(data), "secret title") {
			t.Fatal("invalid encrypted request")
		}
		return &http.Response{StatusCode: 429, Header: http.Header{"Retry-After": []string{"90"}}, Body: http.NoBody}, nil
	})
	sub := domain.PushSubscription{Endpoint: "https://fcm.googleapis.com/fcm/send/test", Keys: testKeys}
	code, delay, err := sender.Send(context.Background(), sub, domain.PushMessage{Title: "secret title"})
	if err != nil || code != 429 || delay != 90*time.Second {
		t.Fatalf("response: %v %v %v", code, delay, err)
	}
	sub.Endpoint = "https://127.0.0.1/private"
	if _, _, err := sender.Send(t.Context(), sub, domain.PushMessage{}); err != domain.ErrInvalidPush {
		t.Fatal("unexpected endpoint accepted")
	}
}
