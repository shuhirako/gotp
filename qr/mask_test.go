package qr

import (
	"slices"
	"testing"
)

func TestMaskIsReversible(t *testing.T) {
	c, err := unmasked([]byte("some text to mask"), Q)
	if err != nil {
		t.Fatal(err)
	}
	before := slices.Clone(c.modules)
	for mask := range numMasks {
		c.applyMask(mask)
		if slices.Equal(c.modules, before) {
			t.Errorf("mask %d changed nothing", mask)
		}
		for i, f := range c.function {
			if f && c.modules[i] != before[i] {
				t.Fatalf("mask %d changed a function module", mask)
			}
		}
		c.applyMask(mask)
		if !slices.Equal(c.modules, before) {
			t.Fatalf("mask %d is not its own inverse", mask)
		}
	}
}

// The automatic choice is the forced mask with the lowest penalty.
func TestAutoMaskIsBest(t *testing.T) {
	const text = "otpauth://totp/Example:alice@example.com?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ&issuer=Example"
	auto, err := Encode(text, M)
	if err != nil {
		t.Fatal(err)
	}
	best := auto.penalty()
	for mask := range numMasks {
		c, err := unmasked([]byte(text), M)
		if err != nil {
			t.Fatal(err)
		}
		c.finish(mask)
		if p := c.penalty(); p < best {
			t.Errorf("mask %d has penalty %d, below the automatic choice with %d", mask, p, best)
		}
	}
}

func TestLinePenalty(t *testing.T) {
	parse := func(s string) []bool {
		line := make([]bool, len(s))
		for i, ch := range s {
			line[i] = ch == '#'
		}
		return line
	}
	tests := []struct {
		line string
		want int
	}{
		{"#.#.#.#.#.#.", 0},
		{"####.", 0},
		{"#####.", 3},
		{"......#", 4},
		{"#######.#.#", 5},
		{"#####.....", 6},
		{"#.###.#....", 40},
		{"....#.###.#", 40},
		{"....#.###.#....", 80},
		{"#.###.#...#", 0},
	}
	for _, tt := range tests {
		if got := linePenalty(parse(tt.line)); got != tt.want {
			t.Errorf("linePenalty(%q) = %d, want %d", tt.line, got, tt.want)
		}
	}
}
