// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package editor

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/gdamore/tcell/v2"
)

var macroDepth int

func cmdMacroRecord(e *Editor) {
	if e.recording {
		e.recording = false
		keys := e.recordBuf
		if e.cmdStart >= 0 && e.cmdStart <= len(keys) {
			keys = keys[:e.cmdStart]
		}
		e.macros[e.recordKey] = append([]macroKey{}, keys...)
		e.recordBuf = nil
		e.Message("Macro recorded on %s (%d keys)", e.recordKey, len(keys))
		return
	}
	e.Message("Press key to assign macro to (Enter = scrap, Esc = cancel)")
	e.drawAll()
	ev := e.nextKey()
	if ev == nil {
		return
	}
	name := KeyName(ev)
	switch name {
	case "Escape":
		e.Message("Macro recording cancelled")
		return
	case "Enter":
		name = "scrap"
	default:
		if e.prefixes[name] {
			ev2 := e.nextKey()
			if ev2 == nil {
				return
			}
			name += " " + secondKeyName(ev2)
		}
	}
	e.recordKey = name
	e.recordBuf = nil
	e.recording = true
	e.Message("Recording macro for %s — use MacroRecord again to stop", name)
}

// playMacro replays keys synchronously.
func (e *Editor) playMacro(m []macroKey) {
	if macroDepth > 16 {
		e.Error("Macro nesting too deep")
		return
	}
	macroDepth++
	defer func() { macroDepth-- }()
	saved := e.playQueue
	e.playQueue = append([]macroKey{}, m...)
	e.inPlayback = true
	for len(e.playQueue) > 0 && !e.quit {
		k := e.playQueue[0]
		e.playQueue = e.playQueue[1:]
		e.HandleKey(tcell.NewEventKey(k.Key, k.Rune, k.Mod))
	}
	e.playQueue = saved
	e.inPlayback = len(saved) > 0
	e.ensureVisible()
}

// PlayKeys replays a list of key names (used by scripts), e.g. ["Home","x"].
func (e *Editor) PlayKeys(names []string) {
	var ks []macroKey
	for _, n := range names {
		if r := []rune(n); len(r) == 1 { // a single character, including " "
			ks = append(ks, macroKey{tcell.KeyRune, r[0], 0})
			continue
		}
		if k, ok := keyFromName(NormalizeKeySpec(n)); ok {
			ks = append(ks, k...)
		}
	}
	e.playMacro(ks)
}

type macroFile map[string][][3]int

func cmdSaveMacros(e *Editor) {
	s, ok := e.Prompt("Save macros to:", ConfigPath("macros.json"), "macrofile")
	if !ok || s == "" {
		return
	}
	mf := macroFile{}
	for k, m := range e.macros {
		var l [][3]int
		for _, x := range m {
			l = append(l, [3]int{int(x.Key), int(x.Rune), int(x.Mod)})
		}
		mf[k] = l
	}
	data, _ := json.MarshalIndent(mf, "", "  ")
	p := expandHome(s)
	os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, data, 0o644); err != nil {
		e.Error("%v", err)
		return
	}
	e.Message("%d macro(s) saved", len(mf))
}

func cmdLoadMacros(e *Editor) {
	s, ok := e.Prompt("Load macros from:", ConfigPath("macros.json"), "macrofile")
	if !ok || s == "" {
		return
	}
	n, err := e.LoadMacros(expandHome(s))
	if err != nil {
		e.Error("%v", err)
		return
	}
	e.Message("%d macro(s) loaded", n)
}

func (e *Editor) LoadMacros(path string) (int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	var mf macroFile
	if err := json.Unmarshal(data, &mf); err != nil {
		return 0, err
	}
	for k, l := range mf {
		var m []macroKey
		for _, x := range l {
			m = append(m, macroKey{tcell.Key(x[0]), rune(x[1]), tcell.ModMask(x[2])})
		}
		e.macros[k] = m
	}
	return len(mf), nil
}

// keyFromName builds synthetic key events for a normalized key name.
func keyFromName(name string) ([]macroKey, bool) {
	if name == "" {
		return nil, false
	}
	var out []macroKey
	parts := splitKeySeq(name)
	for i, p := range parts {
		if i > 0 && len([]rune(p)) == 1 {
			out = append(out, macroKey{tcell.KeyRune, []rune(p)[0], 0})
			continue
		}
		k, ok := singleKey(p)
		if !ok {
			return nil, false
		}
		out = append(out, k)
	}
	return out, true
}

func splitKeySeq(s string) []string {
	var out []string
	cur := ""
	for _, r := range s {
		if r == ' ' && cur != "" {
			out = append(out, cur)
			cur = ""
			continue
		}
		cur += string(r)
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}

func singleKey(n string) (macroKey, bool) {
	if len([]rune(n)) == 1 {
		return macroKey{tcell.KeyRune, []rune(n)[0], 0}, true
	}
	if n == "Space" {
		return macroKey{tcell.KeyRune, ' ', 0}, true
	}
	switch n {
	case "Ctrl-_":
		return macroKey{tcell.KeyCtrlUnderscore, 0, tcell.ModCtrl}, true
	case "Ctrl-\\":
		return macroKey{tcell.KeyCtrlBackslash, 0, tcell.ModCtrl}, true
	case "Ctrl-]":
		return macroKey{tcell.KeyCtrlRightSq, 0, tcell.ModCtrl}, true
	case "Ctrl-^":
		return macroKey{tcell.KeyCtrlCarat, 0, tcell.ModCtrl}, true
	case "Ctrl-Space":
		return macroKey{tcell.KeyCtrlSpace, 0, tcell.ModCtrl}, true
	}
	var mod tcell.ModMask
	for {
		switch {
		case len(n) > 5 && n[:5] == "Ctrl-":
			mod |= tcell.ModCtrl
			n = n[5:]
			continue
		case len(n) > 4 && n[:4] == "Alt-":
			mod |= tcell.ModAlt
			n = n[4:]
			continue
		case len(n) > 6 && n[:6] == "Shift-" && n != "Shift-Tab":
			mod |= tcell.ModShift
			n = n[6:]
			continue
		}
		break
	}
	if len([]rune(n)) == 1 {
		r := []rune(n)[0]
		if mod&tcell.ModCtrl != 0 && r >= 'A' && r <= 'Z' {
			return macroKey{tcell.KeyCtrlA + tcell.Key(r-'A'), r - 'A' + 'a', mod}, true
		}
		if mod&tcell.ModAlt != 0 && r >= 'A' && r <= 'Z' {
			r = r - 'A' + 'a'
		}
		return macroKey{tcell.KeyRune, r, mod}, true
	}
	for k, name := range specialKeyNames {
		if name == n && k != tcell.KeyBackspace2 {
			return macroKey{k, 0, mod}, true
		}
	}
	return macroKey{}, false
}
