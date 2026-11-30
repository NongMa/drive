package main

import (
	"testing"

	"nongma-drive/api"
)

func TestIsImageFile(t *testing.T) {
	cases := []struct {
		name, mime string
		want       bool
	}{
		{"IMG_2657.jpeg", "image/jpeg", true},
		{"photo.WEBP", "image/webp", true},
		{"no-mime.png", "", true},
		{"doc.pdf", "application/pdf", false},
		{"icon.svg", "image/svg+xml", false},
	}
	for _, c := range cases {
		got := isImageFile(api.File{Name: c.name, MimeType: c.mime})
		if got != c.want {
			t.Errorf("isImageFile(%q,%q)=%v want %v", c.name, c.mime, got, c.want)
		}
	}
}

func TestLoadGridThumbWithoutWindow(t *testing.T) {
	a := &app{}
	a.loadGridThumb(api.File{ID: "a", ThumbURL: "https://example.com/thumb"})
	if a.gridThumbLoading != nil {
		t.Fatal("no window should not start a download")
	}
}
