package gotp

import (
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/binary"
	"errors"
	"fmt"
	"hash"
	"strconv"
)

// DefaultDigits is the code length used when Digits is zero.
const DefaultDigits = 6

// Errors returned for invalid settings.
var (
	ErrEmptySecret      = errors.New("gotp: secret is empty")
	ErrInvalidDigits    = errors.New("gotp: digits must be between 6 and 8")
	ErrInvalidAlgorithm = errors.New("gotp: unknown algorithm")
	ErrInvalidPeriod    = errors.New("gotp: period must be a positive whole number of seconds")
	ErrInvalidSkew      = errors.New("gotp: skew must not be negative")
	ErrInvalidTime      = errors.New("gotp: time is before the Unix epoch")
)

// Algorithm is the hash function used inside HMAC.
type Algorithm int

// Supported algorithms. The zero value is SHA1, which is what authenticator
// apps assume unless told otherwise.
const (
	SHA1 Algorithm = iota
	SHA256
	SHA512
)

// String returns the name used in otpauth:// URIs.
func (a Algorithm) String() string {
	switch a {
	case SHA1:
		return "SHA1"
	case SHA256:
		return "SHA256"
	case SHA512:
		return "SHA512"
	}
	return "Algorithm(" + strconv.Itoa(int(a)) + ")"
}

func (a Algorithm) hash() (func() hash.Hash, error) {
	switch a {
	case SHA1:
		return sha1.New, nil
	case SHA256:
		return sha256.New, nil
	case SHA512:
		return sha512.New, nil
	}
	return nil, ErrInvalidAlgorithm
}

// checkDigits applies the default and validates the range.
func checkDigits(digits int) (int, error) {
	if digits == 0 {
		return DefaultDigits, nil
	}
	if digits < 6 || digits > 8 {
		return 0, ErrInvalidDigits
	}
	return digits, nil
}

// generate computes the HOTP value of RFC 4226 section 5.3.
func generate(secret []byte, counter uint64, digits int, alg Algorithm) (string, error) {
	if len(secret) == 0 {
		return "", ErrEmptySecret
	}
	digits, err := checkDigits(digits)
	if err != nil {
		return "", err
	}
	newHash, err := alg.hash()
	if err != nil {
		return "", err
	}

	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], counter)
	mac := hmac.New(newHash, secret)
	mac.Write(msg[:])
	sum := mac.Sum(nil)

	// Dynamic truncation: the low 4 bits of the last byte pick a 4-byte
	// window, whose top bit is dropped.
	offset := sum[len(sum)-1] & 0x0f
	value := binary.BigEndian.Uint32(sum[offset:offset+4]) & 0x7fffffff

	mod := uint32(1)
	for range digits {
		mod *= 10
	}
	return fmt.Sprintf("%0*d", digits, value%mod), nil
}

// equal compares two codes in constant time.
func equal(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
