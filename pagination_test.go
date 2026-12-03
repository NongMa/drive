package main

import (
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"nongma-drive/api"
)

func TestPageCount(t *testing.T) {
	cases := []struct {
		total, size, want int
	}{
		{0, 20, 1},
		{1, 20, 1},
		{20, 20, 1},
		{21, 20, 2},
		{100, 20, 5},
		{101, 20, 6},
		{200, 100, 2},
		{7, 0, 1},
	}
	for _, c := range cases {
		if got := pageCount(c.total, c.size); got != c.want {
			t.Fatalf("pageCount(%d, %d) = %d, want %d", c.total, c.size, got, c.want)
		}
	}
}

func TestPageSizeSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := saveSettings(path, appSettings{PageSize: 50}); err != nil {
		t.Fatal(err)
	}
	if got := loadSettings(path); got.PageSize != 50 {
		t.Fatalf("persisted page size = %d, want 50", got.PageSize)
	}
	// Fresh installs and out-of-range values fall back to the web default.
	for _, size := range []int{0, 7, 101} {
		p := filepath.Join(t.TempDir(), "settings.json")
		if err := saveSettings(p, appSettings{PageSize: size}); err != nil {
			t.Fatal(err)
		}
		if got := loadSettings(p); got.PageSize != 20 {
			t.Fatalf("page size %d normalized to %d, want 20", size, got.PageSize)
		}
	}
}

func TestPaginationControlsRender(t *testing.T) {
	a := &app{
		screen:     "files",
		email:      "test@example.com",
		viewMode:   "list",
		files:      []api.File{{ID: "a", Name: "page2.jpg", MimeType: "image/jpeg"}},
		downloads:  map[string]*downloadTask{},
		expanded:   map[string]bool{},
		page:       2,
		pageSize:   20,
		total:      45,
		totalPages: 3,
		hasMore:    true,
	}
	tt := ui.NewTester(a.view, 1400, 900)
	for _, text := range []string{"第 2 / 3 页 · 共 45 个文件", "每页", "100"} {
		if !tt.HasText(text) {
			t.Fatalf("missing %q in pager, texts: %q", text, tt.Texts())
		}
	}
}

// With 100 per page there may be only one page, but the bottom pager must stay
// visible so the user can go back to 20/50.
func TestPagerVisibleOnSinglePage(t *testing.T) {
	a := &app{
		screen:     "files",
		email:      "test@example.com",
		viewMode:   "list",
		files:      []api.File{{ID: "a", Name: "only.jpg", MimeType: "image/jpeg"}},
		downloads:  map[string]*downloadTask{},
		expanded:   map[string]bool{},
		page:       1,
		pageSize:   100,
		total:      21,
		totalPages: 1,
		hasMore:    false,
	}
	tt := ui.NewTester(a.view, 1400, 900)
	for _, text := range []string{"第 1 / 1 页 · 共 21 个文件", "每页", "20"} {
		if !tt.HasText(text) {
			t.Fatalf("missing %q in single-page pager, texts: %q", text, tt.Texts())
		}
	}
}
