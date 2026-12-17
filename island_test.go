package main

import (
	"path/filepath"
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

func TestDisableQuickUploadPersists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	a := &app{
		settingsPath: path,
		settings:     appSettings{QuickUploadOn: true, MaxDownloads: 1},
		islandWant:   true,
		islandPinned: true,
	}
	a.disableQuickUpload()
	if a.settings.QuickUploadOn || a.islandWant || a.islandPinned {
		t.Fatalf("island still active: %+v", a)
	}
	if loadSettings(path).QuickUploadOn {
		t.Fatal("disabled state was not persisted")
	}
}

// Closing the main window destroys the island; the cleanup must be safe with
// no window/hotkey present and when called twice (e.g. quit + OnClosed).
func TestShutdownIslandIsIdempotent(t *testing.T) {
	a := &app{islandHotkey: defaultIslandShortcut, islandWant: true, islandPinned: true}
	a.shutdownIsland()
	a.shutdownIsland()
	if a.island != nil || a.islandWant || a.islandPinned {
		t.Fatalf("island state not cleared: %+v", a)
	}
}
