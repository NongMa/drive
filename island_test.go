package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestIslandShowsUploadStatus(t *testing.T) {
	a := &app{
		islandOpen: 1,
		islandWant: true,
		uploads: []*uploadTask{
			{ID: "1", Name: "photo.jpg", Status: "uploading", Percent: 42},
			{ID: "2", Name: "doc.pdf", Status: "done", Percent: 100},
		},
	}
	tt := ui.NewTester(a.islandView, islandWidth, islandOpenH)
	for _, text := range []string{"快速上传", "上传中 42%", "已完成", "photo.jpg", "doc.pdf"} {
		if !tt.HasText(text) {
			t.Fatalf("island missing %q", text)
		}
	}
}
