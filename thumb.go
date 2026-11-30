package main

import (
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
	"nongma-drive/api"
)

var imageExts = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".webp": true,
	".gif": true, ".bmp": true,
}

func isImageFile(f api.File) bool {
	mime := strings.ToLower(f.MimeType)
	if strings.HasPrefix(mime, "image/") && !strings.Contains(mime, "svg") {
		return true
	}
	return imageExts[strings.ToLower(filepath.Ext(f.Name))]
}

// loadGridThumb downloads the server's signed thumbnail (Qiniu imageView2
// with fixed width/height) and caches the decoded image for the grid card.
func (a *app) loadGridThumb(f api.File) {
	if a.win == nil || f.ThumbURL == "" {
		return
	}
	if a.gridThumbLoading == nil {
		a.gridThumbLoading = map[string]bool{}
	}
	if a.gridThumbLoading[f.ID] {
		return
	}
	a.gridThumbLoading[f.ID] = true
	a.async(func() {
		data, err := api.FetchAsset(f.ThumbURL)
		a.win.Update(func() {
			if err != nil {
				return
			}
			img, derr := ui.DecodeImage(data)
			if derr != nil {
				return
			}
			if a.gridThumbs == nil {
				a.gridThumbs = map[string]ui.ImageSource{}
			}
			a.gridThumbs[f.ID] = img
		})
	})
}
