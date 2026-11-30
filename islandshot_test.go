package main

import (
	"image/png"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestIslandShot(t *testing.T) {
	a := &app{islandOpen: 1, islandWant: true}
	tt := ui.NewTester(a.islandView, islandWidth, islandOpenH)
	f, err := os.Create(`C:\Users\刘震艳\AppData\Local\Temp\opencode\island-empty-centered.png`)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, tt.Image()); err != nil {
		t.Fatal(err)
	}
}
