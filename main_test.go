package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestLoadEnv(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("RESOURCE_HUB_API=https://example.com/\n"), 0600); err != nil {
		t.Fatal(err)
	}
	old, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(old) })
	t.Setenv("RESOURCE_HUB_API", "")
	loadEnv()
	if got := os.Getenv("RESOURCE_HUB_API"); got != "https://example.com/" {
		t.Fatalf("loaded %q", got)
	}
}

func TestSettingsPersistBaseURL(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := saveSettings(path, appSettings{
		DownloadDir: "/tmp/downloads", MaxDownloads: 2, BaseURL: "https://example.com/",
	}); err != nil {
		t.Fatal(err)
	}
	got := loadSettings(path)
	if got.BaseURL != "https://example.com/" || got.DownloadDir != "/tmp/downloads" || got.MaxDownloads != 2 {
		t.Fatalf("settings round trip: %+v", got)
	}
}

// The server address must be written as soon as it is set (env var, .env or
// the login field), so a reinstall does not fall back to localhost and lose
// the saved session.
func TestSetBasePersistsForReinstall(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	a := &app{settingsPath: path}
	a.settings = loadSettings(path)
	a.setBase("https://nongma.example.com/")
	if a.api == nil || a.api.Base != "https://nongma.example.com" {
		t.Fatalf("api base = %v", a.api)
	}
	if got := loadSettings(path); got.BaseURL != "https://nongma.example.com/" {
		t.Fatalf("persisted base = %q", got.BaseURL)
	}
	// Changing the address again updates the saved value.
	a.setBase("https://other.example.com")
	if got := loadSettings(path); got.BaseURL != "https://other.example.com" {
		t.Fatalf("updated base = %q", got.BaseURL)
	}
}

// The view runs without a window in tests, so the login screen can be
// checked without opening a GUI.
func TestLoginView(t *testing.T) {
	a := &app{base: defaultBaseURL}
	a.setAPI()
	tt := ui.NewTester(a.view, 900, 620)
	for _, text := range []string{"资源管家", "登录以管理你的文件", "服务地址", "邮箱", "密码", "登录"} {
		if !tt.HasText(text) {
			t.Fatalf("missing %q in view, texts: %q", text, tt.Texts())
		}
	}
}
