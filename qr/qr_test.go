package qr

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
)

func TestEncodeVersions(t *testing.T) {
	tests := []struct {
		n       int
		level   Level
		version int
	}{
		{0, L, 1},
		{17, L, 1},
		{18, L, 2},
		{7, H, 1},
		{8, H, 2},
		{213, M, 10},
		{214, M, 11},
		{2953, L, 40},
		{1273, H, 40},
	}
	for _, tt := range tests {
		c, err := Encode(strings.Repeat("a", tt.n), tt.level)
		if err != nil {
			t.Errorf("%d bytes, level %d: %v", tt.n, tt.level, err)
			continue
		}
		if c.version != tt.version || c.Size() != tt.version*4+17 {
			t.Errorf("%d bytes, level %d: version %d, size %d; want version %d",
				tt.n, tt.level, c.version, c.Size(), tt.version)
		}
	}
}

func TestEncodeErrors(t *testing.T) {
	if _, err := Encode(strings.Repeat("a", 2954), L); !errors.Is(err, ErrTooLong) {
		t.Errorf("2954 bytes at L: err = %v", err)
	}
	if _, err := Encode(strings.Repeat("a", 1274), H); !errors.Is(err, ErrTooLong) {
		t.Errorf("1274 bytes at H: err = %v", err)
	}
	for _, level := range []Level{-1, 4} {
		if _, err := Encode("a", level); !errors.Is(err, ErrInvalidLevel) {
			t.Errorf("level %d: err = %v", level, err)
		}
	}
}

func TestEncodeIsDeterministic(t *testing.T) {
	a, _ := Encode("otpauth://totp/alice?secret=GEZDGNBV", M)
	b, _ := Encode("otpauth://totp/alice?secret=GEZDGNBV", M)
	c, _ := Encode("otpauth://totp/alice?secret=GEZDGNBW", M)
	if !bytes.Equal(pngBytes(t, a), pngBytes(t, b)) {
		t.Error("same input gave different symbols")
	}
	if bytes.Equal(pngBytes(t, a), pngBytes(t, c)) {
		t.Error("different input gave the same symbol")
	}
}

func TestBlackOutOfRange(t *testing.T) {
	c, _ := Encode("a", L)
	for _, p := range [][2]int{{-1, 0}, {0, -1}, {c.Size(), 0}, {0, c.Size()}} {
		if c.Black(p[0], p[1]) {
			t.Errorf("Black%v = true", p)
		}
	}
}

func TestImage(t *testing.T) {
	c, err := Encode("hello", M)
	if err != nil {
		t.Fatal(err)
	}
	for _, scale := range []int{1, 3, 8} {
		img := c.Image(scale)
		side := (c.Size() + 8) * scale
		if img.Bounds() != image.Rect(0, 0, side, side) {
			t.Fatalf("scale %d: bounds %v, want %dx%d", scale, img.Bounds(), side, side)
		}
		for y := 0; y < side; y++ {
			for x := 0; x < side; x++ {
				// Out-of-range coordinates are the quiet zone.
				want := color.Gray16{0xffff}
				if c.Black(x/scale-4, y/scale-4) {
					want = color.Gray16{0}
				}
				if got := color.Gray16Model.Convert(img.At(x, y)); got != want {
					t.Fatalf("scale %d: pixel (%d, %d) = %v, want %v", scale, x, y, got, want)
				}
			}
		}
	}
	if got := c.Image(0).Bounds(); got != c.Image(1).Bounds() {
		t.Errorf("scale 0 bounds %v", got)
	}
}

func TestWritePNG(t *testing.T) {
	c, err := Encode("hello", M)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(pngBytes(t, c)))
	if err != nil {
		t.Fatal(err)
	}
	if side := (c.Size() + 8) * 4; img.Bounds().Dx() != side || img.Bounds().Dy() != side {
		t.Errorf("decoded bounds %v", img.Bounds())
	}
}

func pngBytes(t *testing.T, c *Code) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := c.WritePNG(&buf, 4); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
