// Package testimage provides the synthetic test image shared by all the GUI benchmark apps.
package testimage

import (
	"image"
)

// Size is the width and height of the test image in pixels.
const Size = 2048

// Image returns the 2048x2048 synthetic test image.
// It is asymmetric and detailed on purpose: the color gradient shows rotation, the checkerboard shows scaling artifacts, and the circles and diagonal stripes give the eye stable reference points.
func Image() *image.NRGBA {
	return generate()
}

func generate() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, Size, Size))
	pix := img.Pix
	for y := range Size {
		row := pix[y*img.Stride : y*img.Stride+Size*4]
		for x := range Size {
			r := uint8(x * 255 / (Size - 1))
			g := uint8(y * 255 / (Size - 1))
			b := uint8(((x*x + y*y) / (2 * Size)) % 256)
			setPix(row, x, r, g, b)
		}
	}
	drawRegions(img)
	return img
}

// drawRegions adds the checkerboard, the circles, and the diagonal stripes.
func drawRegions(img *image.NRGBA) {
	drawCheckerboard(img)
	drawCircles(img)
	drawStripes(img)
}

// drawCheckerboard fills the top-left 512x512 region with 16px black and white cells.
func drawCheckerboard(img *image.NRGBA) {
	for y := range 512 {
		for x := range 512 {
			v := uint8(255)
			if (x/16+y/16)%2 == 0 {
				v = 0
			}
			set(img, x, y, v, v, v)
		}
	}
}

// drawCircles draws a yellow disc with a red ring in the upper right quadrant.
func drawCircles(img *image.NRGBA) {
	const cx, cy, radius = 1536, 512, 300
	for dy := -radius; dy <= radius; dy++ {
		for dx := -radius; dx <= radius; dx++ {
			d2 := dx*dx + dy*dy
			if d2 > radius*radius {
				continue
			}
			if d2 <= (radius-30)*(radius-30) {
				set(img, cx+dx, cy+dy, 255, 220, 0)
			} else {
				set(img, cx+dx, cy+dy, 255, 0, 0)
			}
		}
	}
}

// drawStripes fills the bottom-right quadrant with alternating diagonal stripes.
func drawStripes(img *image.NRGBA) {
	for y := 1536; y < Size; y++ {
		for x := 1536; x < Size; x++ {
			if (x+y)/32%2 == 0 {
				set(img, x, y, 255, 128, 0)
			} else {
				set(img, x, y, 0, 96, 192)
			}
		}
	}
}

func set(img *image.NRGBA, x, y int, r, g, b uint8) {
	i := y*img.Stride + x*4
	img.Pix[i] = r
	img.Pix[i+1] = g
	img.Pix[i+2] = b
	img.Pix[i+3] = 255
}

func setPix(row []uint8, x int, r, g, b uint8) {
	i := x * 4
	row[i] = r
	row[i+1] = g
	row[i+2] = b
	row[i+3] = 255
}
