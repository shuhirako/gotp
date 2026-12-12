package qr

import (
	"bytes"
	"testing"
)

func TestGFMul(t *testing.T) {
	tests := []struct{ x, y, want byte }{
		{0, 0, 0},
		{1, 1, 1},
		{0, 0xff, 0},
		{1, 0xab, 0xab},
		{2, 0x80, 0x1d}, // overflow reduces by the field polynomial
		{2, 0x40, 0x80},
	}
	for _, tt := range tests {
		if got := gfMul(tt.x, tt.y); got != tt.want {
			t.Errorf("gfMul(%#x, %#x) = %#x, want %#x", tt.x, tt.y, got, tt.want)
		}
		if got := gfMul(tt.y, tt.x); got != tt.want {
			t.Errorf("gfMul(%#x, %#x) = %#x, want %#x", tt.y, tt.x, got, tt.want)
		}
	}
}

// A valid Reed-Solomon codeword, read as a polynomial, has every root of the
// generator as a root: a^0 through a^(degree-1).
func TestRSSyndromesAreZero(t *testing.T) {
	data := []byte("otpauth://totp/Example:alice@example.com?secret=GEZDGNBVGY3TQOJQ")
	for _, degree := range []int{7, 10, 13, 17, 18, 22, 26, 28, 30} {
		ecc := rsRemainder(data, rsDivisor(degree))
		if len(ecc) != degree {
			t.Fatalf("degree %d: %d ecc codewords", degree, len(ecc))
		}
		codeword := append(bytes.Clone(data), ecc...)
		root := byte(1)
		for i := 0; i < degree; i++ {
			var sum byte
			for _, c := range codeword {
				sum = gfMul(sum, root) ^ c
			}
			if sum != 0 {
				t.Errorf("degree %d: syndrome %d = %#x, want 0", degree, i, sum)
			}
			root = gfMul(root, 2)
		}
	}
}

func TestRSDetectsCorruption(t *testing.T) {
	data := []byte("hello, world")
	divisor := rsDivisor(10)
	ecc := rsRemainder(data, divisor)
	data[3] ^= 1
	if bytes.Equal(ecc, rsRemainder(data, divisor)) {
		t.Error("ecc unchanged after flipping a data bit")
	}
}
