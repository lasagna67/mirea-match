package webpush

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"strings"

	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
)

func decode(value string) ([]byte, error) {
	return base64.RawURLEncoding.Strict().DecodeString(strings.TrimRight(value, "="))
}

func encrypt(keys domain.PushSubscriptionKeys, payload []byte) ([]byte, error) {
	ephemeral, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	var salt [16]byte
	rand.Read(salt[:])
	return seal(keys, payload, ephemeral, salt)
}

// RFC 8291 section 3.4 and RFC 8188: a single final aes128gcm record.
func seal(keys domain.PushSubscriptionKeys, payload []byte, ephemeral *ecdh.PrivateKey, salt [16]byte) ([]byte, error) {
	if len(payload) > 3993 {
		return nil, errors.New("push payload too large")
	}
	auth, err := decode(keys.Auth)
	if err != nil || len(auth) != 16 {
		return nil, errors.New("invalid push auth secret")
	}
	receiver, err := decode(keys.P256DH)
	if err != nil {
		return nil, err
	}
	peer, err := ecdh.P256().NewPublicKey(receiver)
	if err != nil {
		return nil, err
	}
	secret, err := ephemeral.ECDH(peer)
	if err != nil {
		return nil, err
	}
	sender := ephemeral.PublicKey().Bytes()
	info := "WebPush: info\x00" + string(receiver) + string(sender)
	ikm, err := hkdf.Key(sha256.New, secret, auth, info, 32)
	if err != nil {
		return nil, err
	}
	key, err := hkdf.Key(sha256.New, ikm, salt[:], "Content-Encoding: aes128gcm\x00", 16)
	if err != nil {
		return nil, err
	}
	nonce, err := hkdf.Key(sha256.New, ikm, salt[:], "Content-Encoding: nonce\x00", 12)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	header := binary.BigEndian.AppendUint32(salt[:], 4096)
	header = append(header, byte(len(sender)))
	header = append(header, sender...)
	return gcm.Seal(header, nonce, append(payload[:len(payload):len(payload)], 2), nil), nil
}
