package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const (
	islandWidth           = 440
	islandOpenH           = 340
	islandClosedH         = 76
	defaultIslandShortcut = "CmdOrCtrl+Shift+U"
	islandAnimMs          = 220
	// Tiny strip at the very top center, just near the notch area, so other
	// apps keep essentially the whole screen.
	hotspotW = 64
	hotspotH = 12
)

func (a *app) setupIsland() {
	win := mygo.NewWindow(mygo.WindowOptions{
		Title:           "快速上传",
		Width:           islandWidth,
		Height:          islandOpenH,
		Hidden:          true,
		Frameless:       true,
		Transparent:     true,
		DisableShadow:   true,
		CornerRadius:    28,
		AlwaysOnTop:     true,
		SkipTaskbar:     true,
		DisableResize:   true,
		DisableMinimize: true,
		DisableMaximize: true,
		Panel:           true,
		Content:         ui.View(a.islandView),
	})
	a.island = win

	win.OnFileDrop(func(e *mygo.FileDropEvent) {
		if len(e.Paths) == 0 {
			return
		}
		a.enqueueUploads(e.Paths, false)
	})

	a.registerIslandHotkey()

	go a.islandPollLoop()
}

// registerIslandHotkey binds (or rebinds) the configurable shortcut. A stale
// registration from a previous instance is unregistered first; failures are
// recorded for the settings panel instead of raising a red toast.
func (a *app) registerIslandHotkey() {
	acc := strings.TrimSpace(a.settings.QuickUploadHotkey)
	if acc == "" {
		acc = defaultIslandShortcut
	}
	if mygo.GlobalShortcut.IsRegistered(acc) {
		mygo.GlobalShortcut.Unregister(acc)
	}
	a.islandHotkey = acc
	err := mygo.GlobalShortcut.RegisterWith(acc, mygo.GlobalShortcutOptions{
		Description: "唤出/收起快速上传面板",
	}, func() {
		a.islandPinned = !a.islandPinned
	})
	if err != nil {
		a.islandHotkeyErr = "快捷键被占用: " + err.Error()
		return
	}
	a.islandHotkeyErr = ""
}

// applyIslandEnabled reacts to the settings toggle immediately.
func (a *app) applyIslandEnabled() {
	if a.island == nil {
		return
	}
	if !a.settings.QuickUploadOn {
		a.islandWant, a.islandPinned = false, false
		a.islandOpen = 0
		a.island.Hide()
	}
}

// shutdownIsland releases the global hotkey and destroys the floating window.
// Called when the main window closes so a hidden always-on-top island cannot
// outlive the app it belongs to. Safe to call more than once.
func (a *app) shutdownIsland() {
	acc := strings.TrimSpace(a.islandHotkey)
	if acc == "" {
		acc = defaultIslandShortcut
	}
	if mygo.GlobalShortcut.IsRegistered(acc) {
		mygo.GlobalShortcut.Unregister(acc)
	}
	a.islandWant, a.islandPinned, a.islandOpen = false, false, 0
	if a.island != nil {
		a.island.Destroy()
		a.island = nil
	}
}

// disableQuickUpload is the island's own close action: it switches the feature
// off and persists the choice, so the user is not forced to reopen the main
// window and dig through settings to get rid of the floating pill.
func (a *app) disableQuickUpload() {
	a.settings.QuickUploadOn = false
	a.islandWant, a.islandPinned, a.islandOpen = false, false, 0
	if a.island != nil {
		a.island.Hide()
	}
	if a.settingsPath != "" {
		_ = saveSettings(a.settingsPath, a.settings)
	}
}

// islandPollLoop runs off the UI thread and posts only state changes to the
// main thread, so the main window never redraws every poll tick.
func (a *app) islandPollLoop() {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for range ticker.C {
		if a.win == nil {
			continue
		}
		a.win.Update(func() {
			win := a.island
			if win == nil || !a.settings.QuickUploadOn {
				return
			}
			d := mygo.Screen.PrimaryDisplay()
			cur := mygo.Screen.CursorScreenPoint()
			cx := d.WorkArea.X + d.WorkArea.Width/2
			inHotspot := cur.Y <= d.WorkArea.Y+hotspotH &&
				cur.X >= cx-hotspotW/2 && cur.X <= cx+hotspotW/2
			overIsland := false
			if win.IsVisible() {
				px, py := win.Position()
				overIsland = cur.X >= px && cur.X <= px+islandWidth &&
					cur.Y >= py && cur.Y <= py+islandOpenH
			}
			want := inHotspot || overIsland || a.islandPinned
			if want == a.islandWant {
				return
			}
			a.islandWant = want
			if want {
				win.SetPosition(cx-islandWidth/2, d.WorkArea.Y)
				win.SetContentSize(islandWidth, islandOpenH)
				win.ShowInactive()
			}
		})
	}
}

func (a *app) islandView(c *ui.Context) {
	// Keep frames coming so the close animation can run after the pointer leaves.
	c.After(60 * time.Millisecond)

	// Transparent root so only the pill and task rows paint anything.
	clearTheme := *c.Theme()
	clearTheme.Background = ui.Transparent
	c.SetTheme(&clearTheme)
	t := c.Theme()
	root := ui.Box(c).Key("island-root").Fill()
	a.islandHovered = root.Hovered()

	// Smooth GPU-driven animation; the window size is NOT changed per frame.
	target := float32(0)
	if a.islandWant {
		target = 1
	}
	a.islandOpen = root.Animate("island-open", target, islandAnimMs*time.Millisecond)
	if !a.islandWant && a.islandOpen < 0.02 && a.island != nil && a.island.IsVisible() {
		a.island.Hide()
	}

	root.Children(func() {
		ui.Column(c).Fill().Padding(8).Children(func() {
			// The island itself: near-black pill with a hairline highlight.
			pill := ui.Box(c).FillWidth().Height(islandClosedH-12).Radius(30).
				Background(ui.Hex("#050507")).Border(1, ui.Hex("#ffffff").Alpha(0.10))
			pill.Children(func() {
				ui.Row(c).Fill().Padding(8, 12).Gap(12).AlignItems(ui.Center).Children(func() {
					orb := ui.Row(c).Width(42).Height(42).Radius(21).
						Background(t.Accent).AlignItems(ui.Center).Justify(ui.Center).
						Border(1, ui.Hex("#ffffff").Alpha(0.25))
					orb.Children(func() {
						ui.Icon(c, iconUpload).FontSize(20).TextColor(ui.Hex("#FFFFFF"))
					})
					ui.Column(c).Gap(2).Width(176).Children(func() {
						ui.Text(c, "快速上传").FontSize(14).Bold().TextColor(ui.Hex("#FFFFFF")).
							MaxLines(1).Ellipsis("…")
						active, done := 0, 0
						for _, tsk := range a.uploads {
							if tsk.Status == "queued" || tsk.Status == "uploading" {
								active++
							} else if tsk.Status == "done" {
								done++
							}
						}
						hint := "拖放文件到此处上传"
						if active > 0 {
							hint = fmt.Sprintf("%d 个文件正在上传", active)
						} else if done > 0 {
							hint = fmt.Sprintf("已完成 %d 个文件", done)
						}
						ui.Text(c, hint).FontSize(11).TextColor(ui.Hex("#9CA3AF")).MaxLines(1).Ellipsis("…")
					})
					ui.Box(c).Grow(1)
					if ui.Button(c, "选择文件").Height(34).Radius(17).
						Background(t.Accent).TextColor(ui.Hex("#FFFFFF")).Clicked() {
						a.pickAndUpload()
					}
					if iconOnlyButton(c, iconX, 26).
						Tooltip("关闭快捷上传面板（可在设置中重新开启）").Clicked() {
						a.disableQuickUpload()
					}
				})
			})

			if a.islandOpen > 0.02 {
				body := ui.Column(c).FillWidth().Height((float32(islandOpenH)-islandClosedH-8)*a.islandOpen).
					Padding(10).Gap(8).Radius(22).
					Background(ui.Hex("#0B0B0F")).Border(1, ui.Hex("#ffffff").Alpha(0.06)).Clip()
				body.Children(func() {
					a.islandTasks(c)
				})
			}
		})
	})
}

func (a *app) islandTasks(c *ui.Context) {
	t := c.Theme()
	if len(a.uploads) == 0 {
		ui.Column(c).Fill().Center().Gap(6).Children(func() {
			ui.Icon(c, iconUpload).FontSize(28).TextColor(ui.Hex("#4B5563"))
			ui.Text(c, "暂无上传任务").FontSize(12).TextColor(ui.Hex("#F5F6F8")).Justify(ui.Center)
			ui.Text(c, "把文件拖到这里，或点击「选择文件」").FontSize(10).
				TextColor(ui.Hex("#9CA3AF")).Justify(ui.Center)
		})
		return
	}
	start := len(a.uploads) - 4
	if start < 0 {
		start = 0
	}
	for i := len(a.uploads) - 1; i >= start; i-- {
		task := a.uploads[i]
		row := ui.Box(c).FillWidth().Padding(10, 12).Radius(14).
			Background(ui.Hex("#14141B")).Border(1, ui.Hex("#ffffff").Alpha(0.05))
		row.Children(func() {
			ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
				kind := fileKind(task.Name, "")
				ui.Box(c).Width(28).Height(28).Radius(9).
					Background(kind.Color.Alpha(0.16)).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
					ui.Icon(c, kind.Icon).FontSize(14).TextColor(kind.Color)
				})
				ui.Column(c).Gap(4).Grow(1).Children(func() {
					ui.Text(c, task.Name).FontSize(11).TextColor(ui.Hex("#F5F6F8")).
						MaxLines(1).Ellipsis("…")
					if task.Status == "queued" || task.Status == "uploading" {
						ui.Progress(c, float64(task.Percent)/100).FillWidth()
					}
				})
				ui.Text(c, uploadStatusLabel(task)).FontSize(10).TextColor(uploadStatusColor(task, t))
			})
		})
	}
}

func uploadStatusLabel(task *uploadTask) string {
	switch task.Status {
	case "uploading":
		return fmt.Sprintf("上传中 %d%%", task.Percent)
	case "done":
		return "已完成"
	case "error":
		return "失败"
	default:
		return "等待中"
	}
}

func uploadStatusColor(task *uploadTask, t *ui.Theme) ui.Color {
	switch task.Status {
	case "uploading":
		return t.Accent
	case "done":
		return ui.Hex("#63dba1")
	case "error":
		return ui.Hex("#ff9095")
	default:
		return t.TextMuted
	}
}
