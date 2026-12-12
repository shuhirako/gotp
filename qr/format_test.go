package qr

import "testing"

// Format information values from the standard.
func TestFormatBits(t *testing.T) {
	tests := []struct {
		level Level
		mask  int
		want  int
	}{
		{M, 0, 0b101010000010010},
		{M, 5, 0b100000011001110},
		{L, 0, 0b111011111000100},
		{L, 7, 0b110100101110110},
		{Q, 0, 0b011010101011111},
		{H, 0, 0b001011010001001},
		{H, 7, 0b000100000111011},
	}
	for _, tt := range tests {
		if got := formatBits(tt.level, tt.mask); got != tt.want {
			t.Errorf("formatBits(%d, %d) = %015b, want %015b", tt.level, tt.mask, got, tt.want)
		}
	}
}

// Version information values from the standard.
func TestVersionBits(t *testing.T) {
	want := map[int]int{
		7:  0b000111110010010100,
		8:  0b001000010110111100,
		21: 0b010101011010000011,
		40: 0b101000110001101001,
	}
	for v, bits := range want {
		if got := versionBits(v); got != bits {
			t.Errorf("versionBits(%d) = %018b, want %018b", v, got, bits)
		}
	}
}

// The format information in the finished symbol matches the chosen mask, in
// both copies.
func TestFormatIsDrawn(t *testing.T) {
	for _, level := range levels {
		for mask := range numMasks {
			c, err := unmasked([]byte("otpauth://totp/alice?secret=GEZDGNBV"), level)
			if err != nil {
				t.Fatal(err)
			}
			c.finish(mask)
			want := formatBits(level, mask)
			n := c.size

			first, second := 0, 0
			for i := 0; i < 15; i++ {
				var x, y int
				switch {
				case i <= 5:
					x, y = 8, i
				case i == 6:
					x, y = 8, 7
				case i == 7:
					x, y = 8, 8
				case i == 8:
					x, y = 7, 8
				default:
					x, y = 14-i, 8
				}
				if c.Black(x, y) {
					first |= 1 << i
				}
				if i < 8 {
					x, y = n-1-i, 8
				} else {
					x, y = 8, n-15+i
				}
				if c.Black(x, y) {
					second |= 1 << i
				}
			}
			if first != want || second != want {
				t.Errorf("level %d mask %d: format copies %015b, %015b; want %015b", level, mask, first, second, want)
			}
		}
	}
}
