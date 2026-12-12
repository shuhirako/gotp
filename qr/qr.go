package qr

import "errors"

// Level is the error correction level: how much of the symbol can be damaged
// or obscured and still be read. Higher levels need a larger symbol for the
// same text.
type Level int

// Error correction levels, with the share of codewords each can recover.
const (
	L Level = iota // about 7%
	M              // about 15%
	Q              // about 25%
	H              // about 30%
)

// Errors returned by Encode.
var (
	ErrTooLong      = errors.New("qr: text is too long for a QR code at this level")
	ErrInvalidLevel = errors.New("qr: unknown error correction level")
)

// Code is an encoded QR code symbol.
type Code struct {
	version int
	level   Level
	size    int
	modules []bool // row-major; true is dark
	// function marks the modules that belong to function patterns. It is
	// only needed while the symbol is built and is nil afterwards.
	function []bool
}

// Encode encodes text at the given error correction level, using the smallest
// QR code version that fits. At level L the limit is 2,953 bytes.
func Encode(text string, level Level) (*Code, error) {
	return encode([]byte(text), level, -1)
}

// encode builds the symbol. A mask of -1 picks the pattern with the lowest
// penalty; 0 to 7 forces one.
func encode(data []byte, level Level, mask int) (*Code, error) {
	c, err := unmasked(data, level)
	if err != nil {
		return nil, err
	}
	if mask < 0 {
		best := -1
		for m := 0; m < 8; m++ {
			c.applyMask(m)
			c.drawFormat(m)
			if p := c.penalty(); best < 0 || p < best {
				mask, best = m, p
			}
			c.applyMask(m) // undo
		}
	}
	c.applyMask(mask)
	c.drawFormat(mask)
	c.function = nil
	return c, nil
}

// unmasked lays out the function patterns and the codewords, before any mask
// is applied.
func unmasked(data []byte, level Level) (*Code, error) {
	if level < L || level > H {
		return nil, ErrInvalidLevel
	}
	version, ok := chooseVersion(len(data), level)
	if !ok {
		return nil, ErrTooLong
	}

	size := version*4 + 17
	c := &Code{
		version:  version,
		level:    level,
		size:     size,
		modules:  make([]bool, size*size),
		function: make([]bool, size*size),
	}
	c.drawFunctionPatterns()
	c.drawCodewords(addECCAndInterleave(dataCodewords(data, version, level), version, level))
	return c, nil
}

// Size returns the width and height of the symbol in modules, without the
// quiet zone. It is 21 for version 1 and grows by 4 per version.
func (c *Code) Size() int { return c.size }

// Black reports whether the module at column x, row y is dark. Coordinates
// outside the symbol are light.
func (c *Code) Black(x, y int) bool {
	return c.contains(x, y) && c.at(x, y)
}
