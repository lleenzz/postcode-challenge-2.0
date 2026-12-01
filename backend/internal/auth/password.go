package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
)

const (
	passwordMemory    = 19 * 1024
	passwordRounds    = 2
	passwordThreads   = 1
	passwordSaltBytes = 16
	passwordHashBytes = 32
	passwordPrefix    = "$argon2id$v=19$m=19456,t=2,p=1$" // #nosec G101 -- public Argon2id parameters.
)

var ErrInvalidPassword = errors.New("password must contain at least 12 characters and at most 256 bytes")

func hashPassword(password string) (string, error) {
	if !validNewPassword(password) {
		return "", ErrInvalidPassword
	}
	salt := make([]byte, passwordSaltBytes)
	rand.Read(salt)
	digest := passwordDigest(password, salt)
	return passwordPrefix + base64.RawStdEncoding.EncodeToString(salt) + "$" +
		base64.RawStdEncoding.EncodeToString(digest), nil
}

func verifyPassword(password, encoded string) bool {
	if !validPassword(password) {
		return false
	}
	payload, ok := strings.CutPrefix(encoded, passwordPrefix)
	if !ok {
		return false
	}
	salt, digest, ok := strings.Cut(payload, "$")
	if !ok || len(salt) != base64.RawStdEncoding.EncodedLen(passwordSaltBytes) ||
		len(digest) != base64.RawStdEncoding.EncodedLen(passwordHashBytes) {
		return false
	}
	saltBytes, err := base64.RawStdEncoding.Strict().DecodeString(salt)
	if err != nil {
		return false
	}
	digestBytes, err := base64.RawStdEncoding.Strict().DecodeString(digest)
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(passwordDigest(password, saltBytes), digestBytes) == 1
}

func validPassword(password string) bool {
	return len(password) <= 256 && utf8.ValidString(password) && utf8.RuneCountInString(password) >= 12
}

// Keep the local blocklist on password creation only so existing users can sign in.
func validNewPassword(password string) bool {
	if !validPassword(password) {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(password)) {
	case "123456789012", "1234567890123", "12345678901234", "123456789012345", "1234567890123456",
		"password1234", "password12345", "password123456", "qwerty123456", "qwertyuiop123", "1q2w3e4r5t6y": // gitleaks:allow — public denylist examples.
		return false
	}
	return true
}

func passwordDigest(password string, salt []byte) []byte {
	return argon2.IDKey([]byte(password), salt, passwordRounds, passwordMemory, passwordThreads, passwordHashBytes)
}
