package qr

// formatLevelBits is the 2-bit level indicator stored in the format
// information. It is not in the same order as the Level constants.
var formatLevelBits = [4]int{L: 1, M: 0, Q: 3, H: 2}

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
