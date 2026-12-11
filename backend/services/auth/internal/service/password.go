package service

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"strings"
	"unicode/utf8"
)

const (
	passwordIterations = 600_000
	passwordSaltSize   = 16
	passwordHashPrefix = "pbkdf2-sha256$600000$"
)

func validPassword(password string, minLength int) bool {
	length := utf8.RuneCountInString(password)
	return length >= minLength && length <= 128 && utf8.ValidString(password)
}

func hashPassword(password string) (string, error) {
	var salt [passwordSaltSize]byte
	rand.Read(salt[:])
	key, err := derivePasswordKey(password, salt[:])
	if err != nil {
		return "", err
	}
	return passwordHashPrefix + hex.EncodeToString(salt[:]) + "$" + hex.EncodeToString(key), nil
}

// Always derive a key, including for unknown users, to reduce timing differences.
func matchesPassword(password, hash string) bool {
	encoded, hasPrefix := strings.CutPrefix(hash, passwordHashPrefix)
	saltHex, keyHex, hasSeparator := strings.Cut(encoded, "$")
	salt, saltErr := hex.DecodeString(saltHex)
	expected, keyErr := hex.DecodeString(keyHex)
	validHash := hasPrefix && hasSeparator && saltErr == nil && keyErr == nil &&
		len(salt) == passwordSaltSize && len(expected) == sha256.Size
	if !validHash {
		salt = make([]byte, passwordSaltSize)
	}
	key, err := derivePasswordKey(password, salt)
	return err == nil && validHash && subtle.ConstantTimeCompare(key, expected) == 1
}

func derivePasswordKey(password string, salt []byte) ([]byte, error) {
	return pbkdf2.Key(sha256.New, password, salt, passwordIterations, sha256.Size)
}
