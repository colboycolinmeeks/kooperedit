// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package editor

import (
	"strings"
	"unicode"

	"github.com/gdamore/tcell/v2"
)

var specialKeyNames = map[tcell.Key]string{
	tcell.KeyUp: "Up", tcell.KeyDown: "Down", tcell.KeyLeft: "Left", tcell.KeyRight: "Right",
	tcell.KeyHome: "Home", tcell.KeyEnd: "End", tcell.KeyPgUp: "PgUp", tcell.KeyPgDn: "PgDn",
	tcell.KeyInsert: "Ins", tcell.KeyDelete: "Del", tcell.KeyEnter: "Enter", tcell.KeyTab: "Tab",
	tcell.KeyBacktab: "Shift-Tab", tcell.KeyBackspace: "Backspace", tcell.KeyBackspace2: "Backspace",
	tcell.KeyEscape: "Escape",
	tcell.KeyF1:     "F1", tcell.KeyF2: "F2", tcell.KeyF3: "F3", tcell.KeyF4: "F4", tcell.KeyF5: "F5",
	tcell.KeyF6: "F6", tcell.KeyF7: "F7", tcell.KeyF8: "F8", tcell.KeyF9: "F9", tcell.KeyF10: "F10",
	tcell.KeyF11: "F11", tcell.KeyF12: "F12",
	// Some terminals report shifted function keys as F13..F24.
	tcell.KeyF13: "Shift-F1", tcell.KeyF14: "Shift-F2", tcell.KeyF15: "Shift-F3", tcell.KeyF16: "Shift-F4",
	tcell.KeyF17: "Shift-F5", tcell.KeyF18: "Shift-F6", tcell.KeyF19: "Shift-F7", tcell.KeyF20: "Shift-F8",
	tcell.KeyF21: "Shift-F9", tcell.KeyF22: "Shift-F10", tcell.KeyF23: "Shift-F11", tcell.KeyF24: "Shift-F12",
}

// KeyName converts a tcell key event to the canonical name used in keymaps,
// e.g. "Ctrl-K", "Alt-X", "F1", "Ctrl-PgUp". A plain printable key returns
// its rune as a one-character string.
func KeyName(ev *tcell.EventKey) string {
	mod := ev.Modifiers()
	k := ev.Key()
	if k == tcell.KeyRune {
		r := ev.Rune()
		if mod&tcell.ModAlt != 0 {
			return "Alt-" + string(unicode.ToUpper(r))
		}
		return string(r)
	}
	if k >= tcell.KeyCtrlA && k <= tcell.KeyCtrlZ &&
		k != tcell.KeyTab && k != tcell.KeyEnter && k != tcell.KeyBackspace {
		name := "Ctrl-" + string(rune('A'+int(k-tcell.KeyCtrlA)))
		if mod&tcell.ModAlt != 0 {
			name = "Alt-" + name
		}
		return name
	}
	switch k {
	case tcell.KeyCtrlBackslash:
		return "Ctrl-\\"
	case tcell.KeyCtrlRightSq:
		return "Ctrl-]"
	case tcell.KeyCtrlUnderscore:
		return "Ctrl-_"
	case tcell.KeyCtrlCarat:
		return "Ctrl-^"
	case tcell.KeyCtrlSpace:
		return "Ctrl-Space"
	}
	base, ok := specialKeyNames[k]
	if !ok {
		return ""
	}
	prefix := ""
	if mod&tcell.ModCtrl != 0 {
		prefix += "Ctrl-"
	}
	if mod&tcell.ModAlt != 0 {
		prefix += "Alt-"
	}
	if mod&tcell.ModShift != 0 && !strings.HasPrefix(base, "Shift-") {
		prefix += "Shift-"
	}
	return prefix + base
}

// NormalizeKeySpec canonicalises a user supplied key description such as
// "ctrl+k b", "alt-x", "^Q F" into the internal form ("Ctrl-K B").
func NormalizeKeySpec(spec string) string {
	fields := strings.Fields(spec)
	for i, f := range fields {
		fields[i] = normalizeOne(f, i > 0)
	}
	return strings.Join(fields, " ")
}

func normalizeOne(f string, second bool) string {
	if len([]rune(f)) == 1 {
		if second {
			return strings.ToUpper(f)
		}
		return f
	}
	if strings.HasPrefix(f, "^") && len(f) == 2 {
		f = "ctrl-" + f[1:]
	}
	f = strings.ReplaceAll(f, "+", "-")
	parts := strings.Split(f, "-")
	key := parts[len(parts)-1]
	if key == "" && len(parts) >= 2 { // e.g. "ctrl--"
		key = "-"
		parts = parts[:len(parts)-1]
	}
	hasCtrl, hasAlt, hasShift := false, false, false
	for _, m := range parts[:len(parts)-1] {
		switch strings.ToLower(m) {
		case "ctrl", "c", "control":
			hasCtrl = true
		case "alt", "a", "meta", "m":
			hasAlt = true
		case "shift", "s":
			hasShift = true
		}
	}
	lk := strings.ToLower(key)
	canon := map[string]string{
		"up": "Up", "down": "Down", "left": "Left", "right": "Right", "home": "Home", "end": "End",
		"pgup": "PgUp", "pageup": "PgUp", "pgdn": "PgDn", "pagedown": "PgDn", "ins": "Ins", "insert": "Ins",
		"del": "Del", "delete": "Del", "enter": "Enter", "return": "Enter", "tab": "Tab",
		"backspace": "Backspace", "bs": "Backspace", "esc": "Escape", "escape": "Escape", "space": "Space",
	}
	if c, ok := canon[lk]; ok {
		key = c
	} else if len(lk) >= 2 && lk[0] == 'f' && lk[1] >= '0' && lk[1] <= '9' {
		key = strings.ToUpper(lk)
	} else {
		key = strings.ToUpper(key)
	}
	if hasShift && key == "Tab" {
		pre := ""
		if hasCtrl {
			pre += "Ctrl-"
		}
		if hasAlt {
			pre += "Alt-"
		}
		return pre + "Shift-Tab"
	}
	if second && hasCtrl && !hasAlt && len(key) == 1 {
		// "Ctrl-K Ctrl-B" is the same as "Ctrl-K B".
		return key
	}
	if second && !hasCtrl && !hasAlt && !hasShift {
		return key
	}
	out := ""
	if hasCtrl {
		out += "Ctrl-"
	}
	if hasAlt {
		out += "Alt-"
	}
	if hasShift {
		out += "Shift-"
	}
	return out + key
}

// secondKeyName normalises the second key of a two-key sequence.
func secondKeyName(ev *tcell.EventKey) string {
	n := KeyName(ev)
	if strings.HasPrefix(n, "Ctrl-") && len(n) == 6 {
		return n[5:]
	}
	if len([]rune(n)) == 1 {
		return strings.ToUpper(n)
	}
	return n
}
