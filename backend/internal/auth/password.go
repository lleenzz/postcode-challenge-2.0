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
	passwordPrefix    = "$argon2id$v=19$m=19456,t=2,p=1$"
)

var ErrInvalidPassword = errors.New("password must contain at least 12 characters and at most 256 bytes")

func hashPassword(password string) (string, error) {
	if !validPassword(password) {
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

func passwordDigest(password string, salt []byte) []byte {
	return argon2.IDKey([]byte(password), salt, passwordRounds, passwordMemory, passwordThreads, passwordHashBytes)
}
