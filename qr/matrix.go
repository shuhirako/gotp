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

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
