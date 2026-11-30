package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"

	"nongma-drive/api"
)

type avatarMeta struct {
	Key       string `json:"key"`
	UpdatedAt string `json:"updatedAt"`
	File      string `json:"file"`
}

func (a *app) avatarMetaPath() string {
	return filepath.Join(a.avatarCacheDir, "avatar.json")
}

func avatarCacheFile(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:16]) + ".jpg"
}

func (a *app) readAvatarMeta() (avatarMeta, bool) {
	var meta avatarMeta
	data, err := os.ReadFile(a.avatarMetaPath())
	if err != nil {
		return meta, false
	}
	if err := json.Unmarshal(data, &meta); err != nil {
		return meta, false
	}
	return meta, true
}

// readCachedAvatarBytes returns the local avatar when the server-reported key
// and update time match the cached copy.
func (a *app) readCachedAvatarBytes(p api.UserProfile) ([]byte, bool) {
	if p.Image == "" {
		return nil, false
	}
	meta, ok := a.readAvatarMeta()
	if !ok || meta.Key != p.Image || meta.UpdatedAt != p.UpdatedAt || meta.File == "" {
		return nil, false
	}
	data, err := os.ReadFile(meta.File)
	if err != nil {
		return nil, false
	}
	return data, true
}

// writeAvatarCache stores the avatar bytes and the key/timestamp they belong
// to, so later launches can skip the remote download.
func (a *app) writeAvatarCache(p api.UserProfile, data []byte) {
	if p.Image == "" || len(data) == 0 {
		return
	}
	if err := os.MkdirAll(a.avatarCacheDir, 0700); err != nil {
		return
	}
	path := filepath.Join(a.avatarCacheDir, avatarCacheFile(p.Image))
	if err := os.WriteFile(path, data, 0600); err != nil {
		return
	}
	meta := avatarMeta{Key: p.Image, UpdatedAt: p.UpdatedAt, File: path}
	body, err := json.Marshal(meta)
	if err != nil {
		return
	}
	_ = os.WriteFile(a.avatarMetaPath(), body, 0600)
}

func (a *app) clearAvatarCache() {
	meta, ok := a.readAvatarMeta()
	if ok && meta.File != "" {
		_ = os.Remove(meta.File)
	}
	_ = os.Remove(a.avatarMetaPath())
}
