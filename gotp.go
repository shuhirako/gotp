package gotp

import (
	"crypto/hmac"
	"crypto/subtle"
	"encoding/binary"
	"errors"
	"fmt"
	"hash"
	"math"
)

// DefaultDigits is the code length used when Digits is zero.
const DefaultDigits = 6

// The code lengths allowed by RFC 4226.
const (
	minDigits = 6
	maxDigits = 8
)

func validDigits(digits int) bool { return digits >= minDigits && digits <= maxDigits }

// Errors returned for invalid settings.
var (
	ErrEmptySecret      = errors.New("gotp: secret is empty")
	ErrInvalidDigits    = errors.New("gotp: digits must be between 6 and 8")
	ErrInvalidAlgorithm = errors.New("gotp: unknown algorithm")
	ErrInvalidPeriod    = errors.New("gotp: period must be a positive whole number of seconds")
	ErrInvalidTime      = errors.New("gotp: time is before the Unix epoch")
)

// params is a validated set of code parameters with defaults applied.
type params struct {
	secret  []byte
	digits  int
	newHash func() hash.Hash
}

// resolve validates the settings shared by HOTP and TOTP and applies the
// default code length. Everything that generates codes or URIs goes through
// it, so the rules cannot differ between them.
func resolve(secret []byte, digits int, alg Algorithm) (params, error) {
	if len(secret) == 0 {
		return params{}, ErrEmptySecret
	}
	if digits == 0 {
		digits = DefaultDigits
	}
	if !validDigits(digits) {
		return params{}, ErrInvalidDigits
	}
	if !alg.valid() {
		return params{}, ErrInvalidAlgorithm
	}
	return params{secret, digits, algorithms[alg].newHash}, nil
}

// code computes the HOTP value of RFC 4226 section 5.3.
func (p params) code(counter uint64) string {
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], counter)
	mac := hmac.New(p.newHash, p.secret)
	mac.Write(msg[:])
	sum := mac.Sum(nil)

	// Dynamic truncation: the low 4 bits of the last byte pick a 4-byte
	// window, whose top bit is dropped.
	offset := sum[len(sum)-1] & 0x0f
	value := binary.BigEndian.Uint32(sum[offset:offset+4]) & 0x7fffffff

	mod := uint32(1)
	for range p.digits {
		mod *= 10
	}
	return fmt.Sprintf("%0*d", p.digits, value%mod)
}

// find returns the first counter in [first, last] whose code is code. Codes
// are compared in constant time and every counter is checked, without
// stopping at a match.
func (p params) find(code string, first, last uint64) (counter uint64, ok bool) {
	got := []byte(code)
	for c := first; ; c++ {
		match := subtle.ConstantTimeCompare(got, []byte(p.code(c))) == 1
		if match && !ok {
			counter, ok = c, true
		}
		if c == last {
			return counter, ok
		}
	}
}

// saturatingAdd returns a + b, or the largest uint64 if that overflows. It
// keeps the last counter passed to find from wrapping around.
func saturatingAdd(a, b uint64) uint64 {
	if sum := a + b; sum >= a {
		return sum
	}
	return math.MaxUint64
}
