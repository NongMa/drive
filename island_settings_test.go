package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestQuickUploadDefaultOn(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	s := loadSettings(path)
	if !s.QuickUploadOn {
		t.Fatal("quick upload panel should default to on")
	}
}

func TestQuickUploadToggle(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := saveSettings(path, appSettings{QuickUploadOn: false, MaxDownloads: 1}); err != nil {
		t.Fatal(err)
	}
	s := loadSettings(path)
	if s.QuickUploadOn {
		t.Fatal("disabled quick upload should stay disabled")
	}
	if err := saveSettings(path, appSettings{QuickUploadOn: true, MaxDownloads: 1}); err != nil {
		t.Fatal(err)
	}
	if !loadSettings(path).QuickUploadOn {
		t.Fatal("re-enabled quick upload should persist")
	}
	_ = os.Remove(path)
}

func TestSettingsShowsIslandSwitch(t *testing.T) {
	a := &app{screen: "files", settingsOpen: true, islandDraft: true, limitDraft: "1"}
	a.setAPI()
	tt := ui.NewTester(a.view, 1400, 900)
	if !tt.HasText("快捷上传面板") {
		t.Fatal("settings missing quick-upload switch label")
	}
}
