package qr

// numMasks is the number of mask patterns the standard defines.
const numMasks = 8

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

// bestMask returns the mask pattern that gives the lowest penalty. The symbol
// is left unmasked.
func (c *Code) bestMask() int {
	best, lowest := 0, -1
	for mask := range numMasks {
		c.applyMask(mask)
		c.drawFormat(mask)
		if p := c.penalty(); lowest < 0 || p < lowest {
			best, lowest = mask, p
		}
		c.applyMask(mask) // undo
	}
	return best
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
