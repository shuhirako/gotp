package qr

import (
	"image"
	"image/color"
	"image/png"
	"io"
)

// quietZone is the light border required around a symbol, in modules.
const quietZone = 4

// Image renders the symbol with each module scale pixels wide, surrounded by
// the 4-module quiet zone that scanners need. A scale below 1 is treated as 1.
func (c *Code) Image(scale int) image.Image {
	if scale < 1 {
		scale = 1
	}
	side := (c.size + 2*quietZone) * scale
	img := image.NewPaletted(image.Rect(0, 0, side, side), color.Palette{color.White, color.Black})
	for y := 0; y < c.size; y++ {
		for x := 0; x < c.size; x++ {
			if !c.at(x, y) {
				continue
			}
			x0, y0 := (x+quietZone)*scale, (y+quietZone)*scale
			for py := y0; py < y0+scale; py++ {
				row := img.Pix[py*img.Stride+x0 : py*img.Stride+x0+scale]
				for i := range row {
					row[i] = 1
				}
			}
		}
	}
	return img
}

// WritePNG writes the image from Image as a PNG.
func (c *Code) WritePNG(w io.Writer, scale int) error {
	return png.Encode(w, c.Image(scale))
}
