package gotp

import (
	"errors"
	"testing"
	"time"
)

// RFC 6238 Appendix B. Each algorithm uses a seed of its own hash length.
func TestTOTPRFC6238(t *testing.T) {
	secrets := map[Algorithm][]byte{
		SHA1:   []byte("12345678901234567890"),
		SHA256: []byte("12345678901234567890123456789012"),
		SHA512: []byte("1234567890123456789012345678901234567890123456789012345678901234"),
	}
	tests := []struct {
		unix int64
		want map[Algorithm]string
	}{
		{59, map[Algorithm]string{SHA1: "94287082", SHA256: "46119246", SHA512: "90693936"}},
		{1111111109, map[Algorithm]string{SHA1: "07081804", SHA256: "68084774", SHA512: "25091201"}},
		{1111111111, map[Algorithm]string{SHA1: "14050471", SHA256: "67062674", SHA512: "99943326"}},
		{1234567890, map[Algorithm]string{SHA1: "89005924", SHA256: "91819424", SHA512: "93441116"}},
		{2000000000, map[Algorithm]string{SHA1: "69279037", SHA256: "90698825", SHA512: "38618901"}},
		{20000000000, map[Algorithm]string{SHA1: "65353130", SHA256: "77737706", SHA512: "47863826"}},
	}
	for _, tt := range tests {
		for alg, want := range tt.want {
			totp := TOTP{Secret: secrets[alg], Digits: 8, Algorithm: alg}
			got, err := totp.At(time.Unix(tt.unix, 0))
			if err != nil {
				t.Fatalf("%v At(%d): %v", alg, tt.unix, err)
			}
			if got != want {
				t.Errorf("%v At(%d) = %s, want %s", alg, tt.unix, got, want)
			}
		}
	}
}

func TestTOTPDefaults(t *testing.T) {
	totp := TOTP{Secret: rfcSecret}
	got, err := totp.At(time.Unix(59, 0))
	if err != nil {
		t.Fatal(err)
	}
	if got != "287082" {
		t.Errorf("At(59) = %s, want 287082", got)
	}
	// 0-29 is step 0, 30-59 is step 1.
	a, _ := totp.At(time.Unix(30, 0))
	b, _ := totp.At(time.Unix(29, 0))
	if a != got || b == got {
		t.Errorf("step boundary: At(30) = %s, At(29) = %s, At(59) = %s", a, b, got)
	}
}

func TestTOTPNow(t *testing.T) {
	totp := TOTP{Secret: rfcSecret, Skew: 1}
	code, err := totp.Now()
	if err != nil {
		t.Fatal(err)
	}
	if !totp.Verify(code, time.Now()) {
		t.Error("Verify(Now()) = false")
	}
}

func TestTOTPPeriod(t *testing.T) {
	totp := TOTP{Secret: rfcSecret, Period: time.Minute}
	a, _ := totp.At(time.Unix(60, 0))
	b, _ := totp.At(time.Unix(119, 0))
	c, _ := totp.At(time.Unix(120, 0))
	if a != b || a == c {
		t.Errorf("60s period: %s %s %s", a, b, c)
	}
	if a != rfc4226Codes[1] || c != rfc4226Codes[2] {
		t.Errorf("60s period codes = %s, %s; want %s, %s", a, c, rfc4226Codes[1], rfc4226Codes[2])
	}
}

func TestTOTPSkew(t *testing.T) {
	now := time.Unix(300, 0) // step 10
	code := func(step int64) string {
		c, err := TOTP{Secret: rfcSecret}.At(time.Unix(step*30, 0))
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	tests := []struct {
		skew int
		step int64
		ok   bool
	}{
		{0, 10, true},
		{0, 9, false},
		{0, 11, false},
		{1, 9, true},
		{1, 11, true},
		{1, 8, false},
		{1, 12, false},
		{2, 8, true},
		{-1, 10, false},
	}
	for _, tt := range tests {
		totp := TOTP{Secret: rfcSecret, Skew: tt.skew}
		step, ok := totp.Match(code(tt.step), now)
		if ok != tt.ok {
			t.Errorf("skew %d, step %d: ok = %v, want %v", tt.skew, tt.step, ok, tt.ok)
		}
		if ok && step != uint64(tt.step) {
			t.Errorf("skew %d: matched step %d, want %d", tt.skew, step, tt.step)
		}
		if totp.Verify(code(tt.step), now) != tt.ok {
			t.Errorf("skew %d, step %d: Verify disagrees with Match", tt.skew, tt.step)
		}
	}
}

func TestTOTPSkewNearEpoch(t *testing.T) {
	totp := TOTP{Secret: rfcSecret, Skew: 3}
	code, _ := totp.At(time.Unix(0, 0))
	step, ok := totp.Match(code, time.Unix(0, 0))
	if !ok || step != 0 {
		t.Errorf("Match at epoch = %d, %v", step, ok)
	}
}

func TestTOTPInvalid(t *testing.T) {
	tests := []struct {
		name string
		totp TOTP
		tm   time.Time
		want error
	}{
		{"empty secret", TOTP{}, time.Unix(59, 0), ErrEmptySecret},
		{"digits", TOTP{Secret: rfcSecret, Digits: 10}, time.Unix(59, 0), ErrInvalidDigits},
		{"algorithm", TOTP{Secret: rfcSecret, Algorithm: -1}, time.Unix(59, 0), ErrInvalidAlgorithm},
		{"sub-second period", TOTP{Secret: rfcSecret, Period: 500 * time.Millisecond}, time.Unix(59, 0), ErrInvalidPeriod},
		{"fractional period", TOTP{Secret: rfcSecret, Period: 1500 * time.Millisecond}, time.Unix(59, 0), ErrInvalidPeriod},
		{"negative period", TOTP{Secret: rfcSecret, Period: -time.Second}, time.Unix(59, 0), ErrInvalidPeriod},
		{"before epoch", TOTP{Secret: rfcSecret}, time.Unix(-1, 0), ErrInvalidTime},
	}
	for _, tt := range tests {
		if _, err := tt.totp.At(tt.tm); !errors.Is(err, tt.want) {
			t.Errorf("%s: At error = %v, want %v", tt.name, err, tt.want)
		}
		if tt.totp.Verify("287082", tt.tm) {
			t.Errorf("%s: Verify = true", tt.name)
		}
	}
}
