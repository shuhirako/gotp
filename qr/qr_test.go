package qr

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestEncodeVersions(t *testing.T) {
	tests := []struct {
		n       int
		level   Level
		version int
	}{
		{0, L, 1},
		{17, L, 1},
		{18, L, 2},
		{7, H, 1},
		{8, H, 2},
		{213, M, 10},
		{214, M, 11},
		{2953, L, 40},
		{1273, H, 40},
	}
	for _, tt := range tests {
		c, err := Encode(strings.Repeat("a", tt.n), tt.level)
		if err != nil {
			t.Errorf("%d bytes, level %d: %v", tt.n, tt.level, err)
			continue
		}
		if c.version != tt.version || c.Size() != tt.version*4+17 {
			t.Errorf("%d bytes, level %d: version %d, size %d; want version %d",
				tt.n, tt.level, c.version, c.Size(), tt.version)
		}
	}
}

func TestEncodeErrors(t *testing.T) {
	if _, err := Encode(strings.Repeat("a", 2954), L); !errors.Is(err, ErrTooLong) {
		t.Errorf("2954 bytes at L: err = %v", err)
	}
	if _, err := Encode(strings.Repeat("a", 1274), H); !errors.Is(err, ErrTooLong) {
		t.Errorf("1274 bytes at H: err = %v", err)
	}
	for _, level := range []Level{-1, 4} {
		if _, err := Encode("a", level); !errors.Is(err, ErrInvalidLevel) {
			t.Errorf("level %d: err = %v", level, err)
		}
	}
}

func TestEncodeIsDeterministic(t *testing.T) {
	a, _ := Encode("otpauth://totp/alice?secret=GEZDGNBV", M)
	b, _ := Encode("otpauth://totp/alice?secret=GEZDGNBV", M)
	c, _ := Encode("otpauth://totp/alice?secret=GEZDGNBW", M)
	if !bytes.Equal(pngBytes(t, a), pngBytes(t, b)) {
		t.Error("same input gave different symbols")
	}
	if bytes.Equal(pngBytes(t, a), pngBytes(t, c)) {
		t.Error("different input gave the same symbol")
	}
}

func TestBlackOutOfRange(t *testing.T) {
	c, _ := Encode("a", L)
	for _, p := range [][2]int{{-1, 0}, {0, -1}, {c.Size(), 0}, {0, c.Size()}} {
		if c.Black(p[0], p[1]) {
			t.Errorf("Black%v = true", p)
		}
	}
}
