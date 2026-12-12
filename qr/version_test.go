package qr

import "testing"

var levels = []Level{L, M, Q, H}

func TestTablesAreConsistent(t *testing.T) {
	for _, level := range levels {
		for v := minVersion; v <= maxVersion; v++ {
			raw := numRawCodewords(v)
			blocks := numBlocks[level][v]
			ecc := eccCodewordsPerBlock[level][v]
			if blocks < 1 || ecc < 7 || ecc > 30 {
				t.Errorf("level %d version %d: blocks %d, ecc %d", level, v, blocks, ecc)
			}
			if data := numDataCodewords(v, level); data <= 0 || data+ecc*blocks != raw {
				t.Errorf("level %d version %d: data %d + ecc %d*%d != raw %d", level, v, data, ecc, blocks, raw)
			}
			// More error correction never leaves more room for data.
			if level > L && numDataCodewords(v, level) >= numDataCodewords(v, level-1) {
				t.Errorf("version %d: level %d holds no less than level %d", v, level, level-1)
			}
			// A larger version always holds more.
			if v > minVersion && numDataCodewords(v, level) <= numDataCodewords(v-1, level) {
				t.Errorf("level %d: version %d holds no more than version %d", level, v, v-1)
			}
		}
	}
}

// Total codewords per version, from the standard.
func TestRawCodewords(t *testing.T) {
	want := map[int]int{1: 26, 2: 44, 3: 70, 6: 172, 7: 196, 10: 346, 14: 581, 21: 1156, 32: 2465, 40: 3706}
	for v, n := range want {
		if got := numRawCodewords(v); got != n {
			t.Errorf("version %d: %d raw codewords, want %d", v, got, n)
		}
	}
}

// Byte mode capacities, from the standard's capacity table.
func TestByteCapacity(t *testing.T) {
	want := map[int][4]int{
		1:  {17, 14, 11, 7},
		2:  {32, 26, 20, 14},
		5:  {106, 84, 60, 44},
		9:  {230, 180, 130, 98},
		10: {271, 213, 151, 119},
		20: {858, 666, 482, 382},
		27: {1465, 1125, 805, 625},
		40: {2953, 2331, 1663, 1273},
	}
	for v, caps := range want {
		for _, level := range levels {
			if got := byteCapacity(v, level); got != caps[level] {
				t.Errorf("version %d level %d: capacity %d, want %d", v, level, got, caps[level])
			}
		}
	}
}

func TestChooseVersion(t *testing.T) {
	for _, level := range levels {
		for v := minVersion; v <= maxVersion; v++ {
			n := byteCapacity(v, level)
			if got, ok := chooseVersion(n, level); !ok || got != v {
				t.Errorf("level %d: %d bytes -> version %d, want %d", level, n, got, v)
			}
			got, ok := chooseVersion(n+1, level)
			if v == maxVersion {
				if ok {
					t.Errorf("level %d: %d bytes fit in version %d", level, n+1, got)
				}
			} else if !ok || got != v+1 {
				t.Errorf("level %d: %d bytes -> version %d, want %d", level, n+1, got, v+1)
			}
		}
	}
}
