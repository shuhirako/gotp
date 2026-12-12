package qr

import (
	"slices"
	"testing"
)

func TestAlignmentPositions(t *testing.T) {
	want := map[int][]int{
		1:  nil,
		2:  {6, 18},
		6:  {6, 34},
		7:  {6, 22, 38},
		14: {6, 26, 46, 66},
		21: {6, 28, 50, 72, 94},
		32: {6, 34, 60, 86, 112, 138},
		36: {6, 24, 50, 76, 102, 128, 154},
		40: {6, 30, 58, 86, 114, 142, 170},
	}
	for v, pos := range want {
		if got := alignmentPositions(v); !slices.Equal(got, pos) {
			t.Errorf("version %d: %v, want %v", v, got, pos)
		}
	}
}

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

func TestFunctionPatterns(t *testing.T) {
	finder := []string{
		"#######",
		"#.....#",
		"#.###.#",
		"#.###.#",
		"#.###.#",
		"#.....#",
		"#######",
	}
	for _, text := range []string{"", "hello", string(make([]byte, 300)), string(make([]byte, 2000))} {
		c, err := Encode(text, M)
		if err != nil {
			t.Fatal(err)
		}
		n := c.Size()
		if n != c.version*4+17 {
			t.Fatalf("size %d for version %d", n, c.version)
		}

		for _, origin := range [][2]int{{0, 0}, {n - 7, 0}, {0, n - 7}} {
			for dy, row := range finder {
				for dx, ch := range row {
					if c.Black(origin[0]+dx, origin[1]+dy) != (ch == '#') {
						t.Fatalf("version %d: finder at %v is wrong at (%d, %d)", c.version, origin, dx, dy)
					}
				}
			}
		}
		// Light separators next to the finders.
		for i := 0; i < 8; i++ {
			for _, p := range [][2]int{{7, i}, {i, 7}, {n - 8, i}, {n - 1 - i, 7}, {7, n - 1 - i}, {i, n - 8}} {
				if c.Black(p[0], p[1]) {
					t.Fatalf("version %d: separator module %v is dark", c.version, p)
				}
			}
		}
		// Timing patterns alternate, starting dark.
		for i := 8; i < n-8; i++ {
			if c.Black(i, 6) != (i%2 == 0) || c.Black(6, i) != (i%2 == 0) {
				t.Fatalf("version %d: timing pattern is wrong at %d", c.version, i)
			}
		}
		if !c.Black(8, n-8) {
			t.Errorf("version %d: dark module is light", c.version)
		}
		// The alignment pattern nearest the bottom right corner.
		if c.version >= 2 {
			p := n - 7
			if !c.Black(p, p) || c.Black(p+1, p) || c.Black(p, p-1) || !c.Black(p+2, p+2) || !c.Black(p-2, p) {
				t.Errorf("version %d: alignment pattern at (%d, %d) is wrong", c.version, p, p)
			}
		}
	}
}

// The format information in the finished symbol matches the chosen mask, in
// both copies.
func TestFormatIsDrawn(t *testing.T) {
	for _, level := range levels {
		for mask := 0; mask < 8; mask++ {
			c, err := encode([]byte("otpauth://totp/alice?secret=GEZDGNBV"), level, mask)
			if err != nil {
				t.Fatal(err)
			}
			if c.mask != mask {
				t.Fatalf("mask = %d, want %d", c.mask, mask)
			}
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

func TestMaskIsReversible(t *testing.T) {
	c, err := encode([]byte("some text to mask"), Q, 0)
	if err != nil {
		t.Fatal(err)
	}
	before := slices.Clone(c.modules)
	for mask := 0; mask < 8; mask++ {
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
	data := []byte("otpauth://totp/Example:alice@example.com?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ&issuer=Example")
	auto, err := encode(data, M, -1)
	if err != nil {
		t.Fatal(err)
	}
	best := auto.penalty()
	for mask := 0; mask < 8; mask++ {
		c, err := encode(data, M, mask)
		if err != nil {
			t.Fatal(err)
		}
		if p := c.penalty(); p < best {
			t.Errorf("mask %d has penalty %d, below the chosen mask %d with %d", mask, p, auto.mask, best)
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
