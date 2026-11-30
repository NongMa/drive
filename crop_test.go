package main

import (
	"image"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCropSourceRect(t *testing.T) {
	orig := image.NewRGBA(image.Rect(0, 0, 400, 200))
	r := cropSourceRect(orig, 1, ui.Point{})
	if r.Dx() != 200 || r.Dy() != 200 || r.Min.X != 100 || r.Min.Y != 0 {
		t.Fatalf("zoom=1 expected centered 200x200, got %v", r)
	}

	r = cropSourceRect(orig, 2, ui.Point{})
	if r.Dx() != 100 || r.Dy() != 100 || r.Min.X != 150 || r.Min.Y != 50 {
		t.Fatalf("zoom=2 expected centered 100x100, got %v", r)
	}

	// Drag the image right: the crop window moves left in source pixels.
	r = cropSourceRect(orig, 1, ui.Point{X: 20})
	if r.Min.X >= 100 {
		t.Fatalf("drag right should reduce src x, got %v", r)
	}
}
