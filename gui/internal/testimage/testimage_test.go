package testimage

import (
	"testing"
)

func TestImage(t *testing.T) {
	img := Image()
	if got := img.Bounds().Dx(); got != Size {
		t.Errorf("width = %d, want %d", got, Size)
	}
	if got := img.Bounds().Dy(); got != Size {
		t.Errorf("height = %d, want %d", got, Size)
	}
	// The checkerboard covers the top-left 512x512 region with 16px cells.
	if r, g, b, _ := img.At(0, 0).RGBA(); r != 0 || g != 0 || b != 0 {
		t.Errorf("pixel (0,0) = (%d,%d,%d), want black", r, g, b)
	}
	if r, _, _, _ := img.At(16, 0).RGBA(); r == 0 {
		t.Errorf("pixel (16,0) should not be black")
	}
	// Outside the regions, the pixel follows the gradient.
	if r, _, _, _ := img.At(1024, 0).RGBA(); r == 0 {
		t.Errorf("pixel (1024,0) should not be black")
	}
}
