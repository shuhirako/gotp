package gotp

import (
	"bytes"
	"testing"
	"time"
)

func TestTOTPURI(t *testing.T) {
	got, err := TOTP{Secret: rfcSecret}.URI("Example", "alice@example.com")
	if err != nil {
		t.Fatal(err)
	}
	want := "otpauth://totp/Example:alice@example.com?secret=" + rfcSecretBase32 +
		"&issuer=Example&algorithm=SHA1&digits=6&period=30"
	if got != want {
		t.Errorf("URI =\n %s\nwant\n %s", got, want)
	}
}

func TestHOTPURI(t *testing.T) {
	got, err := HOTP{Secret: rfcSecret, Digits: 8, Algorithm: SHA256}.URI("", "alice", 42)
	if err != nil {
		t.Fatal(err)
	}
	want := "otpauth://hotp/alice?secret=" + rfcSecretBase32 + "&algorithm=SHA256&digits=8&counter=42"
	if got != want {
		t.Errorf("URI =\n %s\nwant\n %s", got, want)
	}
}

func TestURIEscaping(t *testing.T) {
	got, err := TOTP{Secret: rfcSecret}.URI("Big Corp & Co", "alice smith/admin")
	if err != nil {
		t.Fatal(err)
	}
	want := "otpauth://totp/Big%20Corp%20&%20Co:alice%20smith%2Fadmin?secret=" + rfcSecretBase32 +
		"&issuer=Big%20Corp%20%26%20Co&algorithm=SHA1&digits=6&period=30"
	if got != want {
		t.Errorf("URI =\n %s\nwant\n %s", got, want)
	}
	key, err := ParseURI(got)
	if err != nil {
		t.Fatal(err)
	}
	if key.Issuer != "Big Corp & Co" || key.Account != "alice smith/admin" {
		t.Errorf("parsed issuer %q, account %q", key.Issuer, key.Account)
	}
}

func TestURIRoundTrip(t *testing.T) {
	totp := TOTP{Secret: rfcSecret, Digits: 8, Algorithm: SHA512, Period: time.Minute}
	uri, err := totp.URI("Example", "alice@example.com")
	if err != nil {
		t.Fatal(err)
	}
	key, err := ParseURI(uri)
	if err != nil {
		t.Fatal(err)
	}
	if key.HOTP != nil || key.TOTP == nil {
		t.Fatalf("key = %+v", key)
	}
	got := *key.TOTP
	if !bytes.Equal(got.Secret, totp.Secret) || got.Digits != 8 || got.Algorithm != SHA512 || got.Period != time.Minute {
		t.Errorf("parsed TOTP = %+v", got)
	}
	if key.Issuer != "Example" || key.Account != "alice@example.com" {
		t.Errorf("parsed issuer %q, account %q", key.Issuer, key.Account)
	}

	hotp := HOTP{Secret: rfcSecret}
	uri, err = hotp.URI("Example", "bob", 7)
	if err != nil {
		t.Fatal(err)
	}
	key, err = ParseURI(uri)
	if err != nil {
		t.Fatal(err)
	}
	if key.TOTP != nil || key.HOTP == nil || key.Counter != 7 {
		t.Fatalf("key = %+v", key)
	}
	if !bytes.Equal(key.HOTP.Secret, rfcSecret) || key.HOTP.Digits != 6 || key.HOTP.Algorithm != SHA1 {
		t.Errorf("parsed HOTP = %+v", *key.HOTP)
	}
}

func TestParseURIDefaults(t *testing.T) {
	key, err := ParseURI("otpauth://totp/alice?secret=" + rfcSecretBase32)
	if err != nil {
		t.Fatal(err)
	}
	if key.Issuer != "" || key.Account != "alice" {
		t.Errorf("issuer %q, account %q", key.Issuer, key.Account)
	}
	if key.TOTP.Digits != 6 || key.TOTP.Algorithm != SHA1 || key.TOTP.Period != 30*time.Second {
		t.Errorf("TOTP = %+v", *key.TOTP)
	}
	// A parsed key generates the same codes as the original.
	if code, _ := key.TOTP.At(time.Unix(59, 0)); code != "287082" {
		t.Errorf("code = %s", code)
	}
}

func TestParseURIVariants(t *testing.T) {
	tests := []struct {
		uri             string
		issuer, account string
	}{
		// Encoded colon and the optional space after it.
		{"otpauth://totp/Example%3A%20alice?secret=GEZDGNBV", "Example", "alice"},
		// Issuer only as a parameter.
		{"otpauth://totp/alice?secret=GEZDGNBV&issuer=Example", "Example", "alice"},
		// The parameter wins over the label prefix.
		{"otpauth://totp/Old:alice?secret=GEZDGNBV&issuer=New", "New", "alice"},
		// Upper-case type, lower-case secret and algorithm, "+" as a space.
		{"otpauth://TOTP/alice?secret=gezdgnbv&algorithm=sha256&issuer=Big+Corp", "Big Corp", "alice"},
	}
	for _, tt := range tests {
		key, err := ParseURI(tt.uri)
		if err != nil {
			t.Errorf("ParseURI(%q): %v", tt.uri, err)
			continue
		}
		if key.Issuer != tt.issuer || key.Account != tt.account {
			t.Errorf("ParseURI(%q): issuer %q, account %q", tt.uri, key.Issuer, key.Account)
		}
	}
}

func TestParseURIErrors(t *testing.T) {
	for _, uri := range []string{
		"",
		"https://example.com/",
		"otpauth://steam/alice?secret=GEZDGNBV",
		"otpauth://totp/alice",
		"otpauth://totp/alice?secret=",
		"otpauth://totp/alice?secret=not!base32",
		"otpauth://totp/alice?secret=GEZDGNBV&algorithm=MD5",
		"otpauth://totp/alice?secret=GEZDGNBV&digits=5",
		"otpauth://totp/alice?secret=GEZDGNBV&digits=six",
		"otpauth://totp/alice?secret=GEZDGNBV&period=0",
		"otpauth://totp/alice?secret=GEZDGNBV&period=x",
		"otpauth://totp/alice?secret=GEZDGNBV&period=10000000000",
		"otpauth://totp/alice?secret=GEZDGNBV&period=36028797018963998",
		"otpauth://hotp/alice?secret=GEZDGNBV",
		"otpauth://hotp/alice?secret=GEZDGNBV&counter=-1",
		"otpauth://totp/%zz?secret=GEZDGNBV",
	} {
		if key, err := ParseURI(uri); err == nil {
			t.Errorf("ParseURI(%q) = %+v, want error", uri, key)
		}
	}
}

func TestURIErrors(t *testing.T) {
	if _, err := (TOTP{}).URI("Example", "alice"); err == nil {
		t.Error("empty secret: no error")
	}
	if _, err := (TOTP{Secret: rfcSecret}).URI("Example", ""); err == nil {
		t.Error("empty account: no error")
	}
	if _, err := (TOTP{Secret: rfcSecret}).URI("Ex:ample", "alice"); err == nil {
		t.Error("colon in issuer: no error")
	}
	if _, err := (TOTP{Secret: rfcSecret}).URI("Example", "a:b"); err == nil {
		t.Error("colon in account: no error")
	}
	if _, err := (TOTP{Secret: rfcSecret, Digits: 9}).URI("Example", "alice"); err == nil {
		t.Error("bad digits: no error")
	}
	if _, err := (TOTP{Secret: rfcSecret, Period: time.Millisecond}).URI("Example", "alice"); err == nil {
		t.Error("bad period: no error")
	}
	if _, err := (HOTP{Secret: rfcSecret, Algorithm: 7}).URI("Example", "alice", 0); err == nil {
		t.Error("bad algorithm: no error")
	}
}
