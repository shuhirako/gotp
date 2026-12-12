package qr

import (
	"bytes"
	"testing"
)

var levels = []Level{L, M, Q, H}

func TestTablesAreConsistent(t *testing.T) {
	for _, level := range levels {
		for v := minVersion; v <= maxVersion; v++ {
			raw := numRawDataModules(v) / 8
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
		if got := numRawDataModules(v) / 8; got != n {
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

func TestBitBuffer(t *testing.T) {
	var b bitBuffer
	b.append(0b0100, 4)
	b.append(0b1, 1)
	b.append(0, 0)
	b.append(0b0110011, 7)
	b.append(0xff, 8)
	if b.n != 20 {
		t.Errorf("n = %d, want 20", b.n)
	}
	if want := []byte{0b01001011, 0b00111111, 0b11110000}; !bytes.Equal(b.bytes, want) {
		t.Errorf("bytes = %08b, want %08b", b.bytes, want)
	}
}

func TestDataCodewords(t *testing.T) {
	// "hi" in version 1-M: 16 data codewords.
	got := dataCodewords([]byte("hi"), 1, M)
	want := []byte{
		// 0100 (byte mode), 00000010 (length), 0x68 'h', 0x69 'i', 0000 (terminator)
		0x40, 0x26, 0x86, 0x90,
		0xEC, 0x11, 0xEC, 0x11, 0xEC, 0x11, 0xEC, 0x11, 0xEC, 0x11, 0xEC, 0x11,
	}
	if !bytes.Equal(got, want) {
		t.Errorf("dataCodewords =\n %x\nwant\n %x", got, want)
	}

	// Every version and level is filled exactly, including a full payload
	// where there is no room for the whole terminator.
	for _, level := range levels {
		for v := minVersion; v <= maxVersion; v++ {
			for _, n := range []int{0, 1, byteCapacity(v, level)} {
				cw := dataCodewords(make([]byte, n), v, level)
				if len(cw) != numDataCodewords(v, level) {
					t.Fatalf("version %d level %d, %d bytes: %d codewords, want %d",
						v, level, n, len(cw), numDataCodewords(v, level))
				}
			}
		}
	}
}

func TestInterleave(t *testing.T) {
	// Version 5-Q has 2 blocks of 15 and 2 blocks of 16 data codewords,
	// each with 18 error correction codewords.
	const version, level = 5, Q
	data := make([]byte, numDataCodewords(version, level))
	for i := range data {
		data[i] = byte(i)
	}
	if len(data) != 62 {
		t.Fatalf("data codewords = %d, want 62", len(data))
	}
	got := addECCAndInterleave(data, version, level)
	if len(got) != numRawDataModules(version)/8 {
		t.Fatalf("len = %d, want %d", len(got), numRawDataModules(version)/8)
	}

	// Block starts are 0, 15, 30 and 46.
	wantHead := []byte{0, 15, 30, 46, 1, 16, 31, 47}
	if !bytes.Equal(got[:8], wantHead) {
		t.Errorf("head = %v, want %v", got[:8], wantHead)
	}
	// The last data codewords come from the two long blocks only.
	wantTail := []byte{14, 29, 44, 60, 45, 61}
	if !bytes.Equal(got[56:62], wantTail) {
		t.Errorf("data tail = %v, want %v", got[56:62], wantTail)
	}
	// Error correction is interleaved the same way.
	divisor := rsDivisor(18)
	ecc := [][]byte{
		rsRemainder(data[0:15], divisor), rsRemainder(data[15:30], divisor),
		rsRemainder(data[30:46], divisor), rsRemainder(data[46:62], divisor),
	}
	for i := 0; i < 18; i++ {
		for j := 0; j < 4; j++ {
			if got[62+i*4+j] != ecc[j][i] {
				t.Fatalf("ecc codeword %d of block %d is misplaced", i, j)
			}
		}
	}
}
