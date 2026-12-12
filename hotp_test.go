package gotp

import (
	"errors"
	"testing"
)

var rfcSecret = []byte("12345678901234567890")

// RFC 4226 Appendix D.
var rfc4226Codes = []string{
	"755224", "287082", "359152", "969429", "338314",
	"254676", "287922", "162583", "399871", "520489",
}

func TestHOTPRFC4226(t *testing.T) {
	h := HOTP{Secret: rfcSecret}
	for counter, want := range rfc4226Codes {
		got, err := h.At(uint64(counter))
		if err != nil {
			t.Fatalf("At(%d): %v", counter, err)
		}
		if got != want {
			t.Errorf("At(%d) = %s, want %s", counter, got, want)
		}
		if !h.Verify(want, uint64(counter)) {
			t.Errorf("Verify(%s, %d) = false", want, counter)
		}
	}
}

func TestHOTPVerifyRejects(t *testing.T) {
	h := HOTP{Secret: rfcSecret}
	for _, code := range []string{"", "755225", "75522", "7552240", "287082"} {
		if h.Verify(code, 0) {
			t.Errorf("Verify(%q, 0) = true", code)
		}
	}
}

func TestHOTPSync(t *testing.T) {
	h := HOTP{Secret: rfcSecret}
	tests := []struct {
		code      string
		counter   uint64
		lookAhead int
		next      uint64
		ok        bool
	}{
		{"755224", 0, 0, 1, true},
		{"969429", 0, 3, 4, true},
		{"969429", 0, 2, 0, false},
		{"755224", 1, 5, 0, false}, // never looks backwards
		{"755224", 0, -1, 0, false},
	}
	for _, tt := range tests {
		next, ok := h.Sync(tt.code, tt.counter, tt.lookAhead)
		if next != tt.next || ok != tt.ok {
			t.Errorf("Sync(%s, %d, %d) = %d, %v; want %d, %v",
				tt.code, tt.counter, tt.lookAhead, next, ok, tt.next, tt.ok)
		}
	}
}

func TestHOTPDigits(t *testing.T) {
	// 8 digits of the same truncated value end with the 6-digit code.
	got, err := HOTP{Secret: rfcSecret, Digits: 8}.At(0)
	if err != nil {
		t.Fatal(err)
	}
	if got != "84755224" {
		t.Errorf("8 digits = %s, want 84755224", got)
	}
}

func TestHOTPInvalid(t *testing.T) {
	tests := []struct {
		name string
		h    HOTP
		want error
	}{
		{"empty secret", HOTP{}, ErrEmptySecret},
		{"digits too small", HOTP{Secret: rfcSecret, Digits: 5}, ErrInvalidDigits},
		{"digits too large", HOTP{Secret: rfcSecret, Digits: 9}, ErrInvalidDigits},
		{"negative digits", HOTP{Secret: rfcSecret, Digits: -1}, ErrInvalidDigits},
		{"algorithm", HOTP{Secret: rfcSecret, Algorithm: 99}, ErrInvalidAlgorithm},
	}
	for _, tt := range tests {
		if _, err := tt.h.At(0); !errors.Is(err, tt.want) {
			t.Errorf("%s: At error = %v, want %v", tt.name, err, tt.want)
		}
		if tt.h.Verify("755224", 0) {
			t.Errorf("%s: Verify = true", tt.name)
		}
		if _, ok := tt.h.Sync("755224", 0, 3); ok {
			t.Errorf("%s: Sync ok = true", tt.name)
		}
	}
}
