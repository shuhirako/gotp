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
