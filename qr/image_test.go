package qr

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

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
