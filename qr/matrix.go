package qr

// Coordinates are (x, y) with the origin at the top left.

func (c *Code) at(x, y int) bool { return c.modules[y*c.size+x] }

func (c *Code) contains(x, y int) bool {
	return x >= 0 && x < c.size && y >= 0 && y < c.size
}

// setFunction sets a module and marks it as part of a function pattern, which
// data placement and masking must leave alone.
func (c *Code) setFunction(x, y int, dark bool) {
	c.modules[y*c.size+x] = dark
	c.function[y*c.size+x] = true
}

// alignmentPositions returns the row and column coordinates of the centers
// of the alignment patterns.
func alignmentPositions(version int) []int {
	if version == 1 {
		return nil
	}
	numAlign := version/7 + 2
	step := 26
	if version != 32 {
		step = (version*4 + numAlign*2 + 1) / (numAlign*2 - 2) * 2
	}
	result := make([]int, numAlign)
	result[0] = 6
	for i, pos := numAlign-1, version*4+17-7; i >= 1; i, pos = i-1, pos-step {
		result[i] = pos
	}
	return result
}

// drawFunctionPatterns draws everything except the data: timing, finder and
// alignment patterns, and reserves the format and version areas.
func (c *Code) drawFunctionPatterns() {
	for i := 0; i < c.size; i++ {
		c.setFunction(6, i, i%2 == 0)
		c.setFunction(i, 6, i%2 == 0)
	}

	c.drawFinder(3, 3)
	c.drawFinder(c.size-4, 3)
	c.drawFinder(3, c.size-4)

	pos := alignmentPositions(c.version)
	last := len(pos) - 1
	for i := range pos {
		for j := range pos {
			// The three corners with finder patterns have none.
			if i == 0 && j == 0 || i == 0 && j == last || i == last && j == 0 {
				continue
			}
			c.drawAlignment(pos[i], pos[j])
		}
	}

	c.drawFormat(0) // placeholder; redrawn once the mask is chosen
	c.drawVersion()
}

// drawFinder draws a 7x7 finder pattern centered at (cx, cy) together with
// its one-module light separator.
func (c *Code) drawFinder(cx, cy int) {
	for dy := -4; dy <= 4; dy++ {
		for dx := -4; dx <= 4; dx++ {
			if x, y := cx+dx, cy+dy; c.contains(x, y) {
				dist := max(abs(dx), abs(dy))
				c.setFunction(x, y, dist != 2 && dist != 4)
			}
		}
	}
}

// drawAlignment draws a 5x5 alignment pattern centered at (cx, cy).
func (c *Code) drawAlignment(cx, cy int) {
	for dy := -2; dy <= 2; dy++ {
		for dx := -2; dx <= 2; dx++ {
			c.setFunction(cx+dx, cy+dy, max(abs(dx), abs(dy)) != 1)
		}
	}
}

// formatBits returns the 15-bit format information: level and mask protected
// by a BCH(15,5) code, then XORed with a fixed pattern.
func formatBits(level Level, mask int) int {
	data := formatLevelBits[level]<<3 | mask
	rem := data
	for range 10 {
		rem = rem<<1 ^ (rem>>9)*0x537
	}
	return (data<<10 | rem) ^ 0x5412
}

// drawFormat writes both copies of the format information.
func (c *Code) drawFormat(mask int) {
	bits := formatBits(c.level, mask)
	bit := func(i int) bool { return bits>>i&1 != 0 }

	// First copy, around the top-left finder.
	for i := 0; i <= 5; i++ {
		c.setFunction(8, i, bit(i))
	}
	c.setFunction(8, 7, bit(6))
	c.setFunction(8, 8, bit(7))
	c.setFunction(7, 8, bit(8))
	for i := 9; i < 15; i++ {
		c.setFunction(14-i, 8, bit(i))
	}

	// Second copy, split between the other two finders.
	for i := 0; i < 8; i++ {
		c.setFunction(c.size-1-i, 8, bit(i))
	}
	for i := 8; i < 15; i++ {
		c.setFunction(8, c.size-15+i, bit(i))
	}
	c.setFunction(8, c.size-8, true) // the module that is always dark
}

// versionBits returns the 18-bit version information: the version protected
// by a BCH(18,6) code.
func versionBits(version int) int {
	rem := version
	for range 12 {
		rem = rem<<1 ^ (rem>>11)*0x1F25
	}
	return version<<12 | rem
}

// drawVersion writes both copies of the version information, which exists
// from version 7 up.
func (c *Code) drawVersion() {
	if c.version < 7 {
		return
	}
	bits := versionBits(c.version)
	for i := 0; i < 18; i++ {
		dark := bits>>i&1 != 0
		a, b := c.size-11+i%3, i/3
		c.setFunction(a, b, dark)
		c.setFunction(b, a, dark)
	}
}

// drawCodewords places the codeword bits in the zigzag order of the
// standard, skipping function modules.
func (c *Code) drawCodewords(data []byte) {
	i := 0 // bit index into data
	// Columns are taken in pairs from the right edge.
	for right := c.size - 1; right >= 1; right -= 2 {
		if right == 6 {
			right = 5 // skip the vertical timing pattern
		}
		for vert := 0; vert < c.size; vert++ {
			for j := 0; j < 2; j++ {
				x := right - j
				y := vert
				if (right+1)&2 == 0 { // this pair is read upwards
					y = c.size - 1 - vert
				}
				if c.function[y*c.size+x] || i >= len(data)*8 {
					continue
				}
				c.modules[y*c.size+x] = data[i>>3]>>(7-i&7)&1 != 0
				i++
			}
		}
	}
}

// maskBit reports whether mask pattern number mask inverts module (x, y).
func maskBit(mask, x, y int) bool {
	switch mask {
	case 0:
		return (x+y)%2 == 0
	case 1:
		return y%2 == 0
	case 2:
		return x%3 == 0
	case 3:
		return (x+y)%3 == 0
	case 4:
		return (x/3+y/2)%2 == 0
	case 5:
		return x*y%2+x*y%3 == 0
	case 6:
		return (x*y%2+x*y%3)%2 == 0
	default:
		return ((x+y)%2+x*y%3)%2 == 0
	}
}

// applyMask XORs the data modules with a mask pattern. Applying the same
// mask twice restores the original.
func (c *Code) applyMask(mask int) {
	for y := 0; y < c.size; y++ {
		for x := 0; x < c.size; x++ {
			i := y*c.size + x
			if !c.function[i] && maskBit(mask, x, y) {
				c.modules[i] = !c.modules[i]
			}
		}
	}
}

// Penalty weights from the standard.
const (
	penaltyRun    = 3
	penaltyBlock  = 3
	penaltyFinder = 40
	penaltyRatio  = 10
)

// finderLike is the 1:1:3:1:1 finder ratio with four light modules on one
// side, which scanners could mistake for a finder pattern.
var finderLike = [2][11]bool{
	{true, false, true, true, true, false, true, false, false, false, false},
	{false, false, false, false, true, false, true, true, true, false, true},
}

// penalty scores how hard the symbol is to scan; lower is better.
func (c *Code) penalty() int {
	n := c.size
	result := 0

	// Rows and columns: long runs and finder-like sequences.
	column := make([]bool, n)
	for i := 0; i < n; i++ {
		result += linePenalty(c.modules[i*n : (i+1)*n])
		for j := 0; j < n; j++ {
			column[j] = c.at(i, j)
		}
		result += linePenalty(column)
	}

	// 2x2 blocks of one color.
	for y := 0; y < n-1; y++ {
		for x := 0; x < n-1; x++ {
			v := c.at(x, y)
			if v == c.at(x+1, y) && v == c.at(x, y+1) && v == c.at(x+1, y+1) {
				result += penaltyBlock
			}
		}
	}

	// Imbalance between dark and light, in steps of 5% away from 50%.
	dark := 0
	for _, m := range c.modules {
		if m {
			dark++
		}
	}
	total := n * n
	k := (abs(dark*20-total*10)+total-1)/total - 1
	result += k * penaltyRatio

	return result
}

// linePenalty scores one row or column.
func linePenalty(line []bool) int {
	result := 0

	run := 1
	for i := 1; i < len(line); i++ {
		if line[i] != line[i-1] {
			run = 1
			continue
		}
		run++
		if run == 5 {
			result += penaltyRun
		} else if run > 5 {
			result++
		}
	}

	for i := 0; i+11 <= len(line); i++ {
		for _, pattern := range finderLike {
			if [11]bool(line[i:i+11]) == pattern {
				result += penaltyFinder
			}
		}
	}
	return result
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
