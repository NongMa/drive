package main

import (
	"fmt"
	"image"
	"image/jpeg"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"
	"golang.org/x/image/draw"
)

const cropViewport float32 = 300
const cropOutput = 256

// cropGeometry returns the cover scale, displayed size and drag bounds for the
// current zoom level.
func (a *app) cropGeometry() (base, w, h, maxX, maxY float32) {
	if a.cropOriginal == nil {
		return 1, 0, 0, 0, 0
	}
	b := a.cropOriginal.Bounds()
	ow, oh := float32(b.Dx()), float32(b.Dy())
	minSide := ow
	if oh < minSide {
		minSide = oh
	}
	if minSide <= 0 {
		return 1, 0, 0, 0, 0
	}
	base = cropViewport / minSide
	w = ow * base * float32(a.cropZoom)
	h = oh * base * float32(a.cropZoom)
	maxX = (w - cropViewport) / 2
	maxY = (h - cropViewport) / 2
	if maxX < 0 {
		maxX = 0
	}
	if maxY < 0 {
		maxY = 0
	}
	return
}

// cropSourceRect maps the centered circular crop back to original pixels.
func cropSourceRect(orig image.Image, zoom float64, offset ui.Point) image.Rectangle {
	b := orig.Bounds()
	ow, oh := float64(b.Dx()), float64(b.Dy())
	minSide := math.Min(ow, oh)
	base := float64(cropViewport) / minSide
	scale := base * zoom
	w, h := ow*scale, oh*scale
	side := math.Min(float64(cropViewport)/scale, minSide)
	sx := (w/2 - float64(cropViewport)/2 - float64(offset.X)) / scale
	sy := (h/2 - float64(cropViewport)/2 - float64(offset.Y)) / scale
	sx = math.Max(0, math.Min(ow-side, sx))
	sy = math.Max(0, math.Min(oh-side, sy))
	return image.Rect(int(sx), int(sy), int(sx+side), int(sy+side))
}

func (a *app) cropDialog(c *ui.Context) {
	t := c.Theme()
	ui.Box(c.Key("crop-scrim")).Absolute().Top(0).Left(0).Right(0).Bottom(0).
		ZIndex(30).Background(ui.RGBA(0, 0, 0, 0.55))
	ui.Box(c.Key("crop-center")).Absolute().Top(0).Left(0).Right(0).Bottom(0).
		ZIndex(31).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
		card := ui.Box(c).Width(420).Padding(20).Gap(12).Radius(18).Material(glass.Glass{})
		card.Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "裁剪头像").FontSize(16).Bold().Grow(1)
				if iconOnlyButton(c, iconX, 24).Clicked() {
					a.closeCrop()
				}
			})

			if a.cropBitmap != nil {
				_, w, h, maxX, maxY := a.cropGeometry()
				// Keep the focused point stable when zoom changes.
				if a.cropZoom != a.cropLastZoom {
					ratio := a.cropZoom / a.cropLastZoom
					a.cropOffset.X = float32(math.Max(float64(-maxX), math.Min(float64(maxX), float64(a.cropOffset.X)*ratio)))
					a.cropOffset.Y = float32(math.Max(float64(-maxY), math.Min(float64(maxY), float64(a.cropOffset.Y)*ratio)))
					a.cropLastZoom = a.cropZoom
				}
				ui.Row(c).Fill().Justify(ui.Center).Children(func() {
					ui.Box(c).Width(cropViewport).Height(cropViewport).Radius(cropViewport / 2).Clip().Children(func() {
						img := ui.Row(c).Absolute().Left((cropViewport-w)/2).Top((cropViewport-h)/2).
							Width(w).Height(h).Draggable(&a.cropOffset, ui.DraggableOptions{
							Rigid:  true,
							Bounds: &ui.Rect{X: -maxX, Y: -maxY, W: 2 * maxX, H: 2 * maxY},
						})
						img.Children(func() {
							ui.Image(c, a.cropBitmap).Width(w).Height(h)
						})
					})
				})
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "缩放").FontSize(11).TextColor(t.TextMuted)
					ui.Slider(c, &a.cropZoom, 1, 3).Grow(1)
					ui.Text(c, fmt.Sprintf("%.1fx", a.cropZoom)).FontSize(11).TextColor(t.TextMuted)
				})
			}

			if a.cropErr != "" {
				ui.Text(c, a.cropErr).FontSize(11).TextColor(ui.Hex("#ff9095"))
			}
			ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
				if ghost(c, "取消", 34).Clicked() {
					a.closeCrop()
				}
				if ui.Button(c, "使用图片").Height(34).Radius(9).
					Material(glass.Glass{Tint: t.Accent, Interactive: true}).
					TextColor(t.AccentText).Disabled(a.cropBusy || a.cropBitmap == nil).Clicked() {
					a.applyCrop()
				}
			})
		})
	})
}

func (a *app) closeCrop() {
	if a.cropBitmap != nil {
		a.cropBitmap.ReleasePixels()
	}
	a.cropOpen = false
	a.cropBitmap, a.cropOriginal, a.cropPath = nil, nil, ""
	a.cropErr = ""
}

// applyCrop renders the centered, zoomed square from the original pixels and
// hands the resulting JPEG to the upload path.
func (a *app) applyCrop() {
	if a.cropOriginal == nil {
		return
	}
	a.cropBusy = true
	defer func() { a.cropBusy = false }()

	src := cropSourceRect(a.cropOriginal, a.cropZoom, a.cropOffset)
	out := image.NewRGBA(image.Rect(0, 0, cropOutput, cropOutput))
	draw.CatmullRom.Scale(out, out.Bounds(), a.cropOriginal, src, draw.Over, nil)

	path := filepath.Join(os.TempDir(), fmt.Sprintf("nongma-avatar-%d.jpg", time.Now().UnixNano()))
	f, err := os.Create(path)
	if err != nil {
		a.cropErr = "生成裁剪图片失败: " + err.Error()
		return
	}
	encErr := jpeg.Encode(f, out, &jpeg.Options{Quality: 90})
	closeErr := f.Close()
	if encErr != nil || closeErr != nil {
		a.cropErr = "生成裁剪图片失败"
		return
	}

	a.closeCrop()
	a.uploadAvatarPath(path)
}
