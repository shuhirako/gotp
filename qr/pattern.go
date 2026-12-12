package qr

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

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
