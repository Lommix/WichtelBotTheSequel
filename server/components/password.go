package components

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

// HashPassword returns a salted bcrypt hash. Passwords over 72 bytes fail
// with bcrypt.ErrPasswordTooLong.
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

// CheckPassword reports whether password matches hash. rehash is true for
// the old unsalted SHA-256 hashes, which should be replaced after a login.
func CheckPassword(hash, password string) (ok, rehash bool) {
	if !strings.HasPrefix(hash, "$2") {
		sum := sha256.Sum256([]byte(password))
		legacy := hex.EncodeToString(sum[:])
		return subtle.ConstantTimeCompare([]byte(hash), []byte(legacy)) == 1, true
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil, false
}
