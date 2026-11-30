package main

import (
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestHotkeyCrossPlatform(t *testing.T) {
	// Ctrl on Windows and Cmd/Super on macOS must produce the same key.
	if got := keyAccelerator(ui.Ctrl|ui.Shift, ui.KeyU); got != "CmdOrCtrl+Shift+U" {
		t.Fatalf("ctrl: %q", got)
	}
	if got := keyAccelerator(ui.Super|ui.Shift, ui.KeyU); got != "CmdOrCtrl+Shift+U" {
		t.Fatalf("cmd: %q", got)
	}
	if got := keyAccelerator(ui.Ctrl|ui.Alt, ui.KeyF1); got != "CmdOrCtrl+Alt+F1" {
		t.Fatalf("with alt/f-key: %q", got)
	}
}

func TestDefaultHotkey(t *testing.T) {
	s := loadSettings(filepath.Join(t.TempDir(), "settings.json"))
	if s.QuickUploadHotkey != defaultIslandShortcut {
		t.Fatalf("default hotkey=%q want %q", s.QuickUploadHotkey, defaultIslandShortcut)
	}
}

func TestSettingsShowsHotkey(t *testing.T) {
	a := &app{
		screen: "files", settingsOpen: true, islandDraft: true,
		limitDraft: "1", hotkeyDraft: defaultIslandShortcut,
		islandHotkey: defaultIslandShortcut,
		downloads:    map[string]*downloadTask{},
		expanded:     map[string]bool{},
	}
	a.setAPI()
	tt := ui.NewTester(a.view, 1400, 900)
	for _, label := range []string{displayHotkey(defaultIslandShortcut), "已绑定：" + displayHotkey(defaultIslandShortcut)} {
		if !tt.HasText(label) {
			t.Fatalf("settings missing %q", label)
		}
	}
}
