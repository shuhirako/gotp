package qr

// bitBuffer accumulates bits, most significant first.
type bitBuffer struct {
	bytes []byte
	n     int // number of bits
}

func (b *bitBuffer) append(value uint, bits int) {
	for i := bits - 1; i >= 0; i-- {
		if b.n%8 == 0 {
			b.bytes = append(b.bytes, 0)
		}
		if value>>i&1 != 0 {
			b.bytes[b.n/8] |= 0x80 >> (b.n % 8)
		}
		b.n++
	}
}

// dataCodewords builds the data codewords for a byte mode segment: mode
// indicator, length, payload, terminator and padding.
func dataCodewords(data []byte, version int, level Level) []byte {
	capacity := numDataCodewords(version, level)

	b := bitBuffer{bytes: make([]byte, 0, capacity)}
	b.append(byteMode, modeBits)
	b.append(uint(len(data)), charCountBits(version))
	for _, c := range data {
		b.append(uint(c), 8)
	}

	// Terminator of up to four zero bits, then zero bits to a byte boundary.
	b.append(0, min(4, capacity*8-b.n))
	b.append(0, (8-b.n%8)%8)

	// Alternating pad bytes fill the rest.
	for pad := uint(0xEC); len(b.bytes) < capacity; pad ^= 0xEC ^ 0x11 {
		b.append(pad, 8)
	}
	return b.bytes
}

// addECCAndInterleave splits the data codewords into blocks, appends error
// correction to each, and interleaves them into the final codeword sequence.
func addECCAndInterleave(data []byte, version int, level Level) []byte {
	blocks := numBlocks[level][version]
	eccLen := eccCodewordsPerBlock[level][version]
	raw := numRawCodewords(version)
	numShortBlocks := blocks - raw%blocks
	shortDataLen := raw/blocks - eccLen

	divisor := rsDivisor(eccLen)
	dataBlocks := make([][]byte, blocks)
	eccBlocks := make([][]byte, blocks)
	for i, k := 0, 0; i < blocks; i++ {
		n := shortDataLen
		if i >= numShortBlocks {
			n++ // the later blocks are one codeword longer
		}
		dataBlocks[i] = data[k : k+n]
		eccBlocks[i] = rsRemainder(dataBlocks[i], divisor)
		k += n
	}

	result := make([]byte, 0, raw)
	for i := 0; i <= shortDataLen; i++ {
		for _, block := range dataBlocks {
			if i < len(block) {
				result = append(result, block[i])
			}
		}
	}
	for i := 0; i < eccLen; i++ {
		for _, block := range eccBlocks {
			result = append(result, block[i])
		}
	}
	return result
}
