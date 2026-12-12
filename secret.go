package gotp

import (
	"crypto/rand"
	"encoding/base32"
	"fmt"
	"strings"
)

// DefaultSecretSize is the secret length in bytes recommended by RFC 4226.
const DefaultSecretSize = 20

var secretEncoding = base32.StdEncoding.WithPadding(base32.NoPadding)

// NewSecret returns n cryptographically random bytes. If n is not positive,
// DefaultSecretSize is used.
func NewSecret(n int) []byte {
	if n <= 0 {
		n = DefaultSecretSize
	}
	b := make([]byte, n)
	rand.Read(b) // never fails; see crypto/rand
	return b
}

// EncodeSecret returns the unpadded Base32 form of a secret, as shown by
// authenticator apps and used in otpauth:// URIs.
func EncodeSecret(secret []byte) string {
	return secretEncoding.EncodeToString(secret)
}

var secretCleaner = strings.NewReplacer(" ", "", "-", "", "\t", "", "\n", "", "\r", "", "=", "")

// DecodeSecret parses a Base32 secret. Because people type these by hand, it
// accepts lower case, padding, spaces and hyphens.
func DecodeSecret(s string) ([]byte, error) {
	s = strings.ToUpper(secretCleaner.Replace(s))
	if s == "" {
		return nil, ErrEmptySecret
	}
	b, err := secretEncoding.DecodeString(s)
	if err != nil {
		return nil, fmt.Errorf("gotp: invalid base32 secret: %w", err)
	}
	return b, nil
}
