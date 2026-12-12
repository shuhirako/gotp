package gotp

import (
	"math"
	"strconv"
	"time"
)

// DefaultPeriod is the time step used when Period is zero.
const DefaultPeriod = 30 * time.Second

// TOTP generates and verifies time-based one-time passwords (RFC 6238).
type TOTP struct {
	// Secret is the shared key as raw bytes.
	Secret []byte
	// Digits is the code length, 6 to 8. Zero means 6.
	Digits int
	// Algorithm is the HMAC hash. The zero value is SHA1.
	Algorithm Algorithm
	// Period is how long each code is valid, in whole seconds. Zero means
	// 30 seconds.
	Period time.Duration
	// Skew is how many time steps before and after the current one Verify
	// and Match also accept, to tolerate clock drift. Zero accepts only the
	// current step.
	Skew int
}

// periodSeconds applies the default and validates the period.
func (t TOTP) periodSeconds() (int64, error) {
	p := t.Period
	if p == 0 {
		p = DefaultPeriod
	}
	if p < time.Second || p%time.Second != 0 {
		return 0, ErrInvalidPeriod
	}
	return int64(p / time.Second), nil
}

// step returns the time step number that tm falls in.
func (t TOTP) step(tm time.Time) (uint64, error) {
	secs, err := t.periodSeconds()
	if err != nil {
		return 0, err
	}
	unix := tm.Unix()
	if unix < 0 {
		return 0, ErrInvalidTime
	}
	return uint64(unix / secs), nil
}

// At returns the code that is valid at tm.
func (t TOTP) At(tm time.Time) (string, error) {
	step, err := t.step(tm)
	if err != nil {
		return "", err
	}
	p, err := resolve(t.Secret, t.Digits, t.Algorithm)
	if err != nil {
		return "", err
	}
	return p.code(step), nil
}

// Now returns the code that is valid at the current time.
func (t TOTP) Now() (string, error) {
	return t.At(time.Now())
}

// Verify reports whether code is valid at tm, allowing for Skew.
func (t TOTP) Verify(code string, tm time.Time) bool {
	_, ok := t.Match(code, tm)
	return ok
}

// Match is like Verify but also returns the time step the code belongs to.
// Store the step of the last accepted code and reject any code whose step is
// not greater, so that a code cannot be used twice.
func (t TOTP) Match(code string, tm time.Time) (step uint64, ok bool) {
	if t.Skew < 0 {
		return 0, false
	}
	current, err := t.step(tm)
	if err != nil {
		return 0, false
	}
	p, err := resolve(t.Secret, t.Digits, t.Algorithm)
	if err != nil {
		return 0, false
	}
	skew := uint64(t.Skew)
	first := current - min(skew, current) // no steps before the epoch
	last := current + skew
	if last < current { // overflow
		last = math.MaxUint64
	}
	return p.find(code, first, last)
}

// URI returns an otpauth://totp/ URI that enrolls this key in an authenticator
// app. Issuer may be empty.
func (t TOTP) URI(issuer, account string) (string, error) {
	secs, err := t.periodSeconds()
	if err != nil {
		return "", err
	}
	return buildURI("totp", issuer, account, t.Secret, t.Digits, t.Algorithm,
		"period", strconv.FormatInt(secs, 10))
}
