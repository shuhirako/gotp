package gotp

import (
	"bytes"
	"errors"
	"testing"
)

const rfcSecretBase32 = "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"

func TestNewSecret(t *testing.T) {
	if n := len(NewSecret(0)); n != DefaultSecretSize {
		t.Errorf("len(NewSecret(0)) = %d, want %d", n, DefaultSecretSize)
	}
	if n := len(NewSecret(32)); n != 32 {
		t.Errorf("len(NewSecret(32)) = %d", n)
	}
	if bytes.Equal(NewSecret(20), NewSecret(20)) {
		t.Error("two secrets are identical")
	}
}

func TestEncodeSecret(t *testing.T) {
	if got := EncodeSecret(rfcSecret); got != rfcSecretBase32 {
		t.Errorf("EncodeSecret = %s", got)
	}
	// 1 byte needs padding in standard Base32; none is written.
	if got := EncodeSecret([]byte{0xff}); got != "74" {
		t.Errorf("EncodeSecret(0xff) = %q, want %q", got, "74")
	}
}

func TestDecodeSecret(t *testing.T) {
	for _, s := range []string{
		rfcSecretBase32,
		"gezdgnbvgy3tqojqgezdgnbvgy3tqojq",
		"GEZD GNBV GY3T QOJQ GEZD GNBV GY3T QOJQ",
		"gezd-gnbv-gy3t-qojq-gezd-gnbv-gy3t-qojq\n",
	} {
		got, err := DecodeSecret(s)
		if err != nil {
			t.Errorf("DecodeSecret(%q): %v", s, err)
			continue
		}
		if !bytes.Equal(got, rfcSecret) {
			t.Errorf("DecodeSecret(%q) = %q", s, got)
		}
	}

	if got, err := DecodeSecret("74======"); err != nil || !bytes.Equal(got, []byte{0xff}) {
		t.Errorf("DecodeSecret with padding = %x, %v", got, err)
	}
	if _, err := DecodeSecret(" == "); !errors.Is(err, ErrEmptySecret) {
		t.Errorf("empty input: err = %v", err)
	}
	for _, s := range []string{"GEZD1", "GEZD!", "0189"} {
		if _, err := DecodeSecret(s); err == nil {
			t.Errorf("DecodeSecret(%q) succeeded", s)
		}
	}
}

func TestSecretRoundTrip(t *testing.T) {
	for n := 1; n <= 64; n++ {
		secret := NewSecret(n)
		got, err := DecodeSecret(EncodeSecret(secret))
		if err != nil || !bytes.Equal(got, secret) {
			t.Fatalf("round trip of %d bytes failed: %v", n, err)
		}
	}
}
