package main

import (
	"runtime"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
)

// displayHotkey renders a stored accelerator with the platform's own modifier
// name: Cmd on macOS, Ctrl elsewhere. The stored value stays cross-platform.
func displayHotkey(acc string) string {
	if acc == "" {
		return acc
	}
	name := "Ctrl"
	if runtime.GOOS == "darwin" {
		name = "Cmd"
	}
	return strings.ReplaceAll(acc, "CmdOrCtrl", name)
}

// keyAccelerator builds an accelerator string in the same format MyGo's
// GlobalShortcut expects (e.g. "CmdOrCtrl+Shift+U").
func keyAccelerator(mods ui.Modifiers, key ui.Key) string {
	name := keyName(key)
	if name == "" {
		return ""
	}
	parts := make([]string, 0, 4)
	// On macOS the primary modifier is Command, on Windows/Linux it is Ctrl.
	// Normalize both to MyGo's cross-platform CmdOrCtrl so one recorded
	// shortcut works on every platform.
	if mods&ui.Super != 0 || mods&ui.Ctrl != 0 {
		parts = append(parts, "CmdOrCtrl")
	}
	if mods&ui.Alt != 0 {
		parts = append(parts, "Alt")
	}
	if mods&ui.Shift != 0 {
		parts = append(parts, "Shift")
	}
	parts = append(parts, name)
	return strings.Join(parts, "+")
}

func keyName(k ui.Key) string {
	switch {
	case k >= ui.KeyA && k <= ui.KeyZ:
		return string(rune('A' + k - ui.KeyA))
	case k >= ui.Key0 && k <= ui.Key9:
		return string(rune('0' + k - ui.Key0))
	case k >= ui.KeyF1 && k <= ui.KeyF12:
		return "F" + strconv.Itoa(int(k-ui.KeyF1)+1)
	}
	switch k {
	case ui.KeyEnter:
		return "Enter"
	case ui.KeyEscape:
		return "Escape"
	case ui.KeyBackspace:
		return "Backspace"
	case ui.KeyTab:
		return "Tab"
	case ui.KeySpace:
		return "Space"
	case ui.KeyUp:
		return "Up"
	case ui.KeyDown:
		return "Down"
	case ui.KeyLeft:
		return "Left"
	case ui.KeyRight:
		return "Right"
	}
	return ""
}

// IsRecordable reports whether a captured key can be used as a shortcut.
func isRecordable(k ui.Key) bool {
	return keyName(k) != ""
}
