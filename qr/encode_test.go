package qr

import (
	"bytes"
	"testing"
)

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
	if len(got) != numRawCodewords(version) {
		t.Fatalf("len = %d, want %d", len(got), numRawCodewords(version))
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
