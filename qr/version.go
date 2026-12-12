package qr

const (
	minVersion = 1
	maxVersion = 40
)

// numRawDataModules returns the number of modules left for data and error
// correction after all function patterns are placed.
func numRawDataModules(version int) int {
	result := (16*version+128)*version + 64
	if version >= 2 {
		numAlign := version/7 + 2
		result -= (25*numAlign-10)*numAlign - 55
		if version >= 7 {
			result -= 36 // version information
		}
	}
	return result
}

// numRawCodewords returns the total number of 8-bit codewords, data and
// error correction together. Leftover modules that do not fill a codeword
// stay light.
func numRawCodewords(version int) int {
	return numRawDataModules(version) / 8
}

// numDataCodewords returns how many 8-bit data codewords fit, excluding
// error correction.
func numDataCodewords(version int, level Level) int {
	return numRawCodewords(version) - eccCodewordsPerBlock[level][version]*numBlocks[level][version]
}

// A byte mode segment starts with a 4-bit mode indicator and a length field.
const (
	modeBits = 4
	byteMode = 0b0100
)

// charCountBits returns the width of the byte mode length field.
func charCountBits(version int) int {
	if version <= 9 {
		return 8
	}
	return 16
}

// byteCapacity returns the longest byte mode payload that fits.
func byteCapacity(version int, level Level) int {
	return (numDataCodewords(version, level)*8 - modeBits - charCountBits(version)) / 8
}

// chooseVersion returns the smallest version that holds n bytes.
func chooseVersion(n int, level Level) (int, bool) {
	for v := minVersion; v <= maxVersion; v++ {
		if n <= byteCapacity(v, level) {
			return v, true
		}
	}
	return 0, false
}
