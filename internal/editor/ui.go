// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package editor

import (
	"os"
	"strings"
	"unicode"

	"github.com/gdamore/tcell/v2"
)

func cwd() string {
	d, _ := os.Getwd()
	return d
}

func (e *Editor) pushOverlay(f func()) { e.overlays = append(e.overlays, f) }
func (e *Editor) popOverlay()          { e.overlays = e.overlays[:len(e.overlays)-1] }

// nextKey waits for a key event (ignoring others).
func (e *Editor) nextKey() *tcell.EventKey {
	for {
		ev := e.nextEvent()
		if ev == nil {
			return nil
		}
		if k, ok := ev.(*tcell.EventKey); ok {
			return k
		}
	}
}

// ---------------------------------------------------------------- prompt

// Prompt shows a QEdit style boxed input line. Returns ok=false on Escape.
func (e *Editor) Prompt(title, def, histKey string) (string, bool) {
	if e.screen == nil {
		return def, true
	}
	buf := []rune(def)
	pos := len(buf)
	scroll := 0
	fresh := true // first printable key replaces the default text
	insert := true
	hist := e.history[histKey]
	hi := len(hist)

	w := min(e.W-4, 76)
	if w < 20 {
		w = e.W
	}
	x := (e.W - w) / 2
	y := 2
	if y+3 > e.H {
		y = 0
	}
	field := w - 4
	draw := func() {
		e.drawBox(x, y, w, 3, title, e.Theme.Box)
		if pos < scroll {
			scroll = pos
		}
		if pos >= scroll+field {
			scroll = pos - field + 1
		}
		e.fill(x+2, y+1, field, ' ', e.Theme.Input)
		vis := buf[scroll:]
		if len(vis) > field {
			vis = vis[:field]
		}
		e.put(x+2, y+1, string(vis), e.Theme.Input)
		e.screen.ShowCursor(x+2+pos-scroll, y+1)
	}
	e.pushOverlay(draw)
	defer e.popOverlay()
	for {
		e.drawAll()
		ev := e.nextKey()
		if ev == nil {
			return "", false
		}
		name := KeyName(ev)
		switch name {
		case "Escape":
			return "", false
		case "Enter":
			s := string(buf)
			if s != "" && histKey != "" {
				h := e.history[histKey]
				for i, x := range h {
					if x == s {
						h = append(h[:i], h[i+1:]...)
						break
					}
				}
				e.history[histKey] = append(h, s)
			}
			return s, true
		case "Left", "Ctrl-S":
			if pos > 0 {
				pos--
			}
		case "Right", "Ctrl-D":
			if pos < len(buf) {
				pos++
			}
		case "Home":
			pos = 0
		case "End":
			pos = len(buf)
		case "Ctrl-Left", "Ctrl-A":
			for pos > 0 && !isWordChar(buf[pos-1]) {
				pos--
			}
			for pos > 0 && isWordChar(buf[pos-1]) {
				pos--
			}
		case "Ctrl-Right", "Ctrl-F":
			for pos < len(buf) && isWordChar(buf[pos]) {
				pos++
			}
			for pos < len(buf) && !isWordChar(buf[pos]) {
				pos++
			}
		case "Backspace":
			if pos > 0 {
				buf = append(buf[:pos-1], buf[pos:]...)
				pos--
			}
		case "Del", "Ctrl-G":
			if pos < len(buf) {
				buf = append(buf[:pos], buf[pos+1:]...)
			}
		case "Ctrl-Y":
			buf, pos = nil, 0
		case "Ctrl-T":
			buf = buf[:pos]
		case "Ins", "Ctrl-V":
			insert = !insert
		case "Up", "Ctrl-E":
			if hi > 0 {
				hi--
				buf = []rune(hist[hi])
				pos = len(buf)
			}
		case "Down", "Ctrl-X":
			if hi < len(hist)-1 {
				hi++
				buf = []rune(hist[hi])
				pos = len(buf)
			} else {
				hi = len(hist)
				buf, pos = nil, 0
			}
		case "Ctrl-P": // literal
			k := e.nextKey()
			if k != nil {
				r := k.Rune()
				if k.Key() != tcell.KeyRune {
					r = rune(k.Key())
				}
				buf = append(buf[:pos], append([]rune{r}, buf[pos:]...)...)
				pos++
			}
		default:
			if ev.Key() == tcell.KeyRune && ev.Modifiers()&tcell.ModAlt == 0 {
				if fresh {
					buf, pos = nil, 0
				}
				r := ev.Rune()
				if insert || pos >= len(buf) {
					buf = append(buf[:pos], append([]rune{r}, buf[pos:]...)...)
				} else {
					buf[pos] = r
				}
				pos++
			}
		}
		fresh = false
	}
}

// ---------------------------------------------------------------- questions

// Ask shows a message and waits for one of the characters in valid
// (case-insensitive). Returns 0 on Escape.
func (e *Editor) Ask(msg, valid string) rune {
	if e.screen == nil {
		return 0
	}
	valid = strings.ToUpper(valid)
	w := min(len([]rune(msg))+6, e.W)
	x := (e.W - w) / 2
	y := 2
	draw := func() {
		e.drawBox(x, y, w, 3, "", e.Theme.Box)
		e.put(x+3, y+1, msg, e.Theme.Box)
		e.screen.ShowCursor(x+3+len([]rune(msg)), y+1)
	}
	e.pushOverlay(draw)
	defer e.popOverlay()
	for {
		e.drawAll()
		ev := e.nextKey()
		if ev == nil {
			return 0
		}
		if ev.Key() == tcell.KeyEscape {
			return 0
		}
		r := unicode.ToUpper(ev.Rune())
		if ev.Key() == tcell.KeyEnter && strings.ContainsRune(valid, '\r') {
			return '\r'
		}
		if ev.Key() == tcell.KeyRune && strings.ContainsRune(valid, r) {
			return r
		}
	}
}

// YesNo asks a Y/N question. Returns 'Y', 'N' or 0 for Escape.
func (e *Editor) YesNo(msg string) rune { return e.Ask(msg+" (Y/N)? ", "YN") }

// ---------------------------------------------------------------- pick list

// Pick shows a scrollable list and returns the chosen index or -1.
func (e *Editor) Pick(title string, items []string, initial int) int {
	if e.screen == nil || len(items) == 0 {
		return -1
	}
	sel := max(0, min(initial, len(items)-1))
	top := 0
	typed := ""
	maxw := len([]rune(title)) + 4
	for _, it := range items {
		maxw = max(maxw, len([]rune(it)))
	}
	w := min(maxw+4, e.W-2)
	h := min(len(items)+2, e.H-2)
	x := (e.W - w) / 2
	y := max(1, (e.H-h)/2)
	rows := h - 2
	draw := func() {
		e.drawBox(x, y, w, h, title, e.Theme.Box)
		if sel < top {
			top = sel
		}
		if sel >= top+rows {
			top = sel - rows + 1
		}
		for i := 0; i < rows && top+i < len(items); i++ {
			s := e.Theme.Menu
			if top+i == sel {
				s = e.Theme.MenuSel
			}
			e.fill(x+1, y+1+i, w-2, ' ', s)
			txt := []rune(items[top+i])
			if len(txt) > w-4 {
				txt = append([]rune{'…'}, txt[len(txt)-(w-5):]...)
			}
			e.put(x+2, y+1+i, string(txt), s)
		}
		e.screen.HideCursor()
	}
	e.pushOverlay(draw)
	defer e.popOverlay()
	for {
		e.drawAll()
		ev := e.nextKey()
		if ev == nil {
			return -1
		}
		switch KeyName(ev) {
		case "Escape":
			return -1
		case "Enter":
			return sel
		case "Up", "Ctrl-E":
			if sel > 0 {
				sel--
			}
			typed = ""
		case "Down", "Ctrl-X":
			if sel < len(items)-1 {
				sel++
			}
			typed = ""
		case "PgUp", "Ctrl-R":
			sel = max(0, sel-rows)
		case "PgDn", "Ctrl-C":
			sel = min(len(items)-1, sel+rows)
		case "Home", "Ctrl-PgUp":
			sel = 0
		case "End", "Ctrl-PgDn":
			sel = len(items) - 1
		case "Backspace":
			if typed != "" {
				typed = typed[:len(typed)-1]
			}
		default:
			if ev.Key() == tcell.KeyRune {
				typed += strings.ToLower(string(ev.Rune()))
				for i, it := range items {
					base := strings.ToLower(it)
					if j := strings.LastIndexAny(strings.TrimSuffix(base, "/"), "/\\"); j >= 0 {
						base = base[j+1:]
					}
					if strings.HasPrefix(base, typed) || strings.HasPrefix(strings.ToLower(it), typed) {
						sel = i
						break
					}
				}
			}
		}
	}
}

// ---------------------------------------------------------------- text viewer

// ShowText displays read-only text in a scrollable box.
func (e *Editor) ShowText(title string, lines []string) {
	if e.screen == nil {
		return
	}
	top := 0
	w := e.W - 4
	h := e.H - 2
	x, y := 2, 1
	rows := h - 2
	draw := func() {
		e.drawBox(x, y, w, h, title, e.Theme.Help)
		for i := 0; i < rows && top+i < len(lines); i++ {
			e.drawHelpLine(x+2, y+1+i, w-4, lines[top+i])
		}
		hint := " ↑↓ PgUp PgDn scroll · Esc to close "
		e.put(x+w-len([]rune(hint))-2, y+h-1, hint, e.Theme.BoxTitle)
		e.screen.HideCursor()
	}
	e.pushOverlay(draw)
	defer e.popOverlay()
	maxTop := max(0, len(lines)-rows)
	for {
		e.drawAll()
		ev := e.nextKey()
		if ev == nil {
			return
		}
		switch KeyName(ev) {
		case "Escape", "Enter", "q", "F1":
			return
		case "Up", "Ctrl-E":
			top = max(0, top-1)
		case "Down", "Ctrl-X":
			top = min(maxTop, top+1)
		case "PgUp", "Ctrl-R":
			top = max(0, top-rows)
		case "PgDn", "Ctrl-C", " ":
			top = min(maxTop, top+rows)
		case "Home", "Ctrl-PgUp":
			top = 0
		case "End", "Ctrl-PgDn":
			top = maxTop
		}
	}
}

// drawHelpLine renders text where segments wrapped in {braces} are keys.
func (e *Editor) drawHelpLine(x, y, w int, s string) {
	style := e.Theme.Help
	n := 0
	for _, r := range s {
		if r == '{' {
			style = e.Theme.HelpKey
			continue
		}
		if r == '}' {
			style = e.Theme.Help
			continue
		}
		if n >= w {
			break
		}
		e.screen.SetContent(x+n, y, r, nil, style)
		n++
	}
}

// ---------------------------------------------------------------- menus

type MenuItem struct {
	Label    string // '&' marks the hotkey letter
	Cmd      string
	Fn       func()
	Sep      bool
	Check    func() bool
	Disabled bool
}

type Menu struct {
	Title string
	Items []*MenuItem
}

func hotkey(label string) (rune, string) {
	i := strings.IndexRune(label, '&')
	if i >= 0 && i+1 < len(label) {
		r := []rune(label[i+1:])[0]
		return unicode.ToUpper(r), strings.Replace(label, "&", "", 1)
	}
	return 0, label
}

// keyFor finds a key bound to cmd for display in menus.
func (e *Editor) keyFor(cmd string) string {
	best := ""
	for k, b := range e.keymap {
		if b.Fn == nil && strings.EqualFold(b.Cmd, cmd) {
			// Prefer short single keys, Alt keys and function keys.
			if best == "" || keyRank(k) < keyRank(best) || (keyRank(k) == keyRank(best) && k < best) {
				best = k
			}
		}
	}
	best = strings.ReplaceAll(best, "Ctrl-_", "Ctrl-/") // what the user presses
	return strings.ReplaceAll(best, "Ctrl-", "^")
}

func keyRank(k string) int {
	switch {
	case strings.HasPrefix(k, "Alt-") && !strings.Contains(k, " "):
		return 0
	case strings.HasPrefix(k, "F") && len(k) <= 3:
		return 1
	case strings.HasPrefix(k, "Ctrl-") && !strings.Contains(k, " ") && len(k) == 6:
		return 2
	case !strings.Contains(k, " "):
		return 3
	}
	return 4
}

// Titles are drawn as " Title " with one extra space between them, or none
// when that would not fit the screen width.
func (e *Editor) menuX(i int) int {
	gap := 3
	total := 1
	for _, m := range e.menus {
		_, t := hotkey(m.Title)
		total += len([]rune(t)) + 3
	}
	if total-1 > e.W {
		gap = 2
	}
	x := 1
	for j := 0; j < i; j++ {
		_, t := hotkey(e.menus[j].Title)
		x += len([]rune(t)) + gap
	}
	return x
}

// MenuLoop runs the pull down menu system starting with menu index cur.
// It works with the keyboard and the mouse.
func (e *Editor) MenuLoop(cur int) {
	if e.screen == nil || len(e.menus) == 0 {
		return
	}
	var chosen *MenuItem
	selectable := func(m *Menu, i int) bool { return !m.Items[i].Sep && !m.Items[i].Disabled }
	firstSel := func(m *Menu) int {
		for i := range m.Items {
			if selectable(m, i) {
				return i
			}
		}
		return 0
	}
	sel := firstSel(e.menus[cur])
	var dx, dw int // drop-down position and width
	geometry := func() {
		m := e.menus[cur]
		dw = 0
		for _, it := range m.Items {
			_, l := hotkey(it.Label)
			dw = max(dw, len([]rune(l))+len([]rune(e.itemKey(it)))+4)
		}
		dw += 4
		dx = e.menuX(cur) - 1
		if dx+dw > e.W {
			dx = max(0, e.W-dw)
		}
	}
	draw := func() {
		e.fill(0, 0, e.W, ' ', e.Theme.MenuBar)
		for i, m := range e.menus {
			hk, t := hotkey(m.Title)
			x := e.menuX(i)
			base, hot := e.Theme.MenuBar, e.Theme.MenuHot
			if i == cur {
				base, hot = e.Theme.MenuSel, e.Theme.MenuSelHot
			}
			e.put(x, 0, " ", base)
			done := false
			for k, r := range []rune(t) {
				s := base
				if !done && unicode.ToUpper(r) == hk {
					s = hot
					done = true
				}
				e.screen.SetContent(x+1+k, 0, r, nil, s)
			}
			e.put(x+1+len([]rune(t)), 0, " ", base)
		}
		geometry()
		e.drawMenuBox(dx, 1, dw, e.menus[cur].Items, sel)
	}
	menuAtX := func(x int) int {
		for i, m := range e.menus {
			_, t := hotkey(m.Title)
			mx := e.menuX(i)
			if x >= mx && x < mx+len([]rune(t))+2 {
				return i
			}
		}
		return -1
	}
	e.pushOverlay(draw)
	func() {
		defer e.popOverlay()
		var buttons tcell.ButtonMask
		for {
			e.drawAll()
			ev := e.nextEvent()
			if ev == nil {
				return
			}
			m := e.menus[cur]
			move := func(d int) {
				for n := 0; n < len(m.Items); n++ {
					sel = (sel + d + len(m.Items)) % len(m.Items)
					if selectable(m, sel) {
						return
					}
				}
			}
			if me, ok := ev.(*tcell.EventMouse); ok {
				mx, my := me.Position()
				b := me.Buttons() & (tcell.Button1 | tcell.Button2 | tcell.Button3)
				pressed := b &^ buttons
				released := buttons &^ b
				buttons = b
				geometry()
				idx := my - 2
				inDrop := mx >= dx && mx < dx+dw && idx >= 0 && idx < len(m.Items)
				switch {
				case my == 0 && (pressed != 0 || b != 0):
					if i := menuAtX(mx); i >= 0 && i != cur {
						cur = i
						sel = firstSel(e.menus[cur])
					}
				case inDrop:
					if selectable(m, idx) {
						sel = idx
						if pressed != 0 || released != 0 {
							chosen = m.Items[idx]
							return
						}
					}
				case pressed != 0:
					return // click outside closes the menu
				}
				continue
			}
			kev, ok := ev.(*tcell.EventKey)
			if !ok {
				continue
			}
			name := KeyName(kev)
			switch name {
			case "Escape", "F10":
				return
			case "Left", "Ctrl-S":
				cur = (cur - 1 + len(e.menus)) % len(e.menus)
				sel = firstSel(e.menus[cur])
			case "Right", "Ctrl-D":
				cur = (cur + 1) % len(e.menus)
				sel = firstSel(e.menus[cur])
			case "Up", "Ctrl-E":
				move(-1)
			case "Down", "Ctrl-X":
				move(1)
			case "Home":
				sel = firstSel(m)
			case "End":
				sel = len(m.Items) - 1
				if !selectable(m, sel) {
					move(-1)
				}
			case "Enter":
				if selectable(m, sel) {
					chosen = m.Items[sel]
				}
				return
			default:
				if kev.Key() == tcell.KeyRune {
					r := unicode.ToUpper(kev.Rune())
					if kev.Modifiers()&tcell.ModAlt != 0 {
						for i, mm := range e.menus {
							if hk, _ := hotkey(mm.Title); hk == r {
								cur = i
								sel = firstSel(mm)
							}
						}
						continue
					}
					for i, it := range m.Items {
						if hk, _ := hotkey(it.Label); hk == r && selectable(m, i) {
							chosen = it
							return
						}
					}
				}
			}
		}
	}()
	if chosen != nil {
		e.snapshotRestoreLine()
		if chosen.Fn != nil {
			e.runBinding(Binding{Fn: chosen.Fn})
		} else {
			e.dispatch(Binding{Cmd: chosen.Cmd})
		}
		e.afterCommand()
	}
}

func (e *Editor) itemKey(it *MenuItem) string {
	if it.Cmd == "" {
		return ""
	}
	return e.keyFor(it.Cmd)
}

// AddMenuItem adds an item to the named menu (creating the menu if needed).
func (e *Editor) AddMenuItem(menu string, item *MenuItem) {
	for _, m := range e.menus {
		_, t := hotkey(m.Title)
		if strings.EqualFold(t, menu) || strings.EqualFold(m.Title, menu) {
			m.Items = append(m.Items, item)
			return
		}
	}
	e.menus = append(e.menus, &Menu{Title: menu, Items: []*MenuItem{item}})
}
