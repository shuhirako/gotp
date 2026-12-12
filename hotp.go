package gotp

import "strconv"

// HOTP generates and verifies counter-based one-time passwords (RFC 4226).
type HOTP struct {
	// Secret is the shared key as raw bytes.
	Secret []byte
	// Digits is the code length, 6 to 8. Zero means 6.
	Digits int
	// Algorithm is the HMAC hash. The zero value is SHA1.
	Algorithm Algorithm
}

// At returns the code for the given counter.
func (h HOTP) At(counter uint64) (string, error) {
	return generate(h.Secret, counter, h.Digits, h.Algorithm)
}

// Verify reports whether code is the code for exactly this counter.
func (h HOTP) Verify(code string, counter uint64) bool {
	want, err := h.At(counter)
	return err == nil && equal(code, want)
}

// Sync looks for code at counter and at the lookAhead counters after it, which
// lets the server catch up when the user generated codes without using them.
// On a match it returns the counter to store for the next verification, which
// is one past the matching counter.
func (h HOTP) Sync(code string, counter uint64, lookAhead int) (next uint64, ok bool) {
	if lookAhead < 0 {
		return 0, false
	}
	for i := 0; i <= lookAhead; i++ {
		c := counter + uint64(i)
		if c < counter { // overflow
			break
		}
		want, err := h.At(c)
		if err != nil {
			return 0, false
		}
		if !ok && equal(code, want) {
			next, ok = c+1, true
		}
	}
	return next, ok
}

// URI returns an otpauth://hotp/ URI that enrolls this key in an authenticator
// app, starting from the given counter. Issuer may be empty.
func (h HOTP) URI(issuer, account string, counter uint64) (string, error) {
	return buildURI("hotp", issuer, account, h.Secret, h.Digits, h.Algorithm,
		"counter", strconv.FormatUint(counter, 10))
}
