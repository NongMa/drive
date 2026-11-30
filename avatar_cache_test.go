package main

import (
	"bytes"
	"testing"

	"nongma-drive/api"
)

func TestAvatarCache(t *testing.T) {
	a := &app{avatarCacheDir: t.TempDir()}
	p := api.UserProfile{Image: "avatars/u/1.jpg", UpdatedAt: "2026-11-30T10:00:00Z"}

	data, ok := a.readCachedAvatarBytes(p)
	if ok || len(data) != 0 {
		t.Fatal("empty cache should miss")
	}

	a.writeAvatarCache(p, []byte("avatar-bytes"))
	data, ok = a.readCachedAvatarBytes(p)
	if !ok || !bytes.Equal(data, []byte("avatar-bytes")) {
		t.Fatalf("cache hit failed: ok=%v data=%q", ok, data)
	}

	newer := p
	newer.UpdatedAt = "2026-12-01T10:00:00Z"
	if _, ok := a.readCachedAvatarBytes(newer); ok {
		t.Fatal("changed update time must invalidate cache")
	}
	other := p
	other.Image = "avatars/u/2.jpg"
	if _, ok := a.readCachedAvatarBytes(other); ok {
		t.Fatal("changed image key must invalidate cache")
	}

	a.clearAvatarCache()
	if _, ok := a.readCachedAvatarBytes(p); ok {
		t.Fatal("cache should be cleared")
	}
}
