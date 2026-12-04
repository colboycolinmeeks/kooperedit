// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package editor

import (
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/gdamore/tcell/v2"
)

// mouseState tracks buttons between events so presses, drags and releases
// can be told apart.
type mouseState struct {
	buttons    tcell.ButtonMask
	dragging   bool
	dragWin    *Window
	lastClick  time.Time
	lastPos    Pos
	clickCount int
}

// windowAt returns the window containing screen cell (x, y).
func (e *Editor) windowAt(x, y int) (int, *Window) {
	for i, w := range e.Windows {
		if w.H > 0 && y >= w.Y && y < w.Y+w.H && x >= w.X && x < w.X+w.width(e) {
			return i, w
		}
	}
	return -1, nil
}

// posAt converts screen coordinates inside window w to a buffer position.
func (e *Editor) posAt(w *Window, x, y int) Pos {
	ln := w.Top + y - w.Y - 1
	if ln < 0 {
		ln = 0
	}
	if ln >= w.Buf.LineCount() {
		ln = w.Buf.LineCount() - 1
		return Pos{ln, len(w.Buf.Line(ln))}
	}
	vis := x - w.X - e.gutter(w) + w.Left
	if vis < 0 {
		vis = 0
	}
	line := w.Buf.Line(ln)
	return Pos{ln, min(e.idxForVis(line, vis), len(line))}
}

// HandleMouse processes a mouse event in the main editing loop.
func (e *Editor) HandleMouse(ev *tcell.EventMouse) {
	if len(e.Windows) == 0 {
		return
	}
	x, y := ev.Position()
	btn := ev.Buttons()
	prev := e.mouse.buttons
	e.mouse.buttons = btn & (tcell.Button1 | tcell.Button2 | tcell.Button3)
	pressed := btn &^ prev

	switch {
	case btn&tcell.WheelUp != 0, btn&tcell.WheelDown != 0:
		if _, w := e.windowAt(x, y); w != nil {
			d := 3
			if btn&tcell.WheelUp != 0 {
				d = -3
			}
			w.Top = max(0, min(w.Top+d, w.Buf.LineCount()-1))
			// Keep the cursor inside the window, as editors usually do.
			if w == e.Win() {
				if w.Cursor.Line < w.Top {
					e.moveVertical(w.Top)
				} else if w.Cursor.Line >= w.Top+w.textRows() {
					e.moveVertical(w.Top + w.textRows() - 1)
				}
			} else {
				w.Cursor.Line = max(w.Top, min(w.Cursor.Line, w.Top+w.textRows()-1))
			}
		}
		return

	case pressed&tcell.Button1 != 0:
		i, w := e.windowAt(x, y)
		if w == nil {
			return
		}
		if i != e.win {
			e.win = i
		}
		if y == w.Y { // status line: just activate the window
			return
		}
		e.snapshotRestoreLine()
		p := e.posAt(w, x, y)
		now := time.Now()
		if now.Sub(e.mouse.lastClick) < 400*time.Millisecond && p == e.mouse.lastPos {
			e.mouse.clickCount++
		} else {
			e.mouse.clickCount = 1
		}
		e.mouse.lastClick, e.mouse.lastPos = now, p
		switch e.mouse.clickCount {
		case 2: // double click: select word
			e.setCursor(p)
			e.Exec("MarkWord")
			if e.hasSelHere() {
				e.setCursor(e.nextPos(e.Block.End))
			}
			e.selActive = false
			e.message = ""
			return
		case 3: // triple click: select line
			e.setCursor(Pos{p.Line, 0})
			e.Exec("SelectLine")
			return
		}
		if ev.Modifiers()&tcell.ModShift != 0 {
			e.startSel()
			e.setCursor(p)
			e.updateSel()
			return
		}
		e.setCursor(p)
		e.selAnchor, e.selActive, e.selBuf = p, false, e.Buf()
		if e.vscode() && !e.Block.Open {
			e.Block = Block{}
		}
		e.mouse.dragging = true
		e.mouse.dragWin = w

	case btn&tcell.Button1 != 0 && e.mouse.dragging:
		w := e.mouse.dragWin
		if w != e.Win() {
			return
		}
		// Dragging above or below the window scrolls it.
		if y <= w.Y && w.Top > 0 {
			w.Top--
			y = w.Y + 1
		} else if y >= w.Y+w.H && w.Top+w.textRows() < w.Buf.LineCount() {
			w.Top++
			y = w.Y + w.H - 1
		}
		y = max(w.Y+1, min(y, w.Y+w.H-1))
		p := e.posAt(w, x, y)
		if p == e.Cursor() && !e.selActive {
			return
		}
		e.selActive = true
		e.setCursor(p)
		e.updateSel()

	case btn&tcell.Button1 == 0 && prev&tcell.Button1 != 0:
		e.mouse.dragging = false

	case pressed&tcell.Button2 != 0:
		e.contextMenu(x, y)

	case pressed&tcell.Button3 != 0:
		// Middle click pastes, as on X11.
		if i, w := e.windowAt(x, y); w != nil && y != w.Y {
			e.win = i
			e.setCursor(e.posAt(w, x, y))
			e.dispatch(Binding{Cmd: "Paste"})
		}
	}
	e.afterCommand()
}

// ---------------------------------------------------------------- paste

// readPaste collects a bracketed paste (after its start event) and inserts
// it as plain text, without auto-indent or word wrap.
func (e *Editor) readPaste() {
	var sb strings.Builder
	for {
		ev := e.screen.PollEvent()
		if ev == nil {
			break
		}
		if p, ok := ev.(*tcell.EventPaste); ok && p.End() {
			break
		}
		k, ok := ev.(*tcell.EventKey)
		if !ok {
			continue
		}
		switch k.Key() {
		case tcell.KeyRune:
			sb.WriteRune(k.Rune())
		case tcell.KeyEnter:
			sb.WriteByte('\n')
		case tcell.KeyTab:
			sb.WriteByte('\t')
		default:
			if k.Key() < 32 {
				sb.WriteRune(rune(k.Key()))
			}
		}
	}
	e.PasteText(sb.String())
}

// PasteText inserts text as if pasted, replacing a VS Code style selection.
func (e *Editor) PasteText(t string) {
	if t == "" || len(e.Windows) == 0 {
		return
	}
	t = strings.ReplaceAll(strings.ReplaceAll(t, "\r\n", "\n"), "\r", "\n")
	e.edit("", func() {
		if e.vscode() && e.hasSelHere() {
			e.deleteBlockText()
			e.Block = Block{}
		}
		c := e.clampCol(e.Cursor())
		if c != e.Cursor() && e.vscode() {
			e.Win().Cursor = c
		}
		e.Win().Cursor = e.Buf().Insert(e.Cursor(), t)
	})
	e.Win().desiredVis = -1
	e.selActive = false
}

// ---------------------------------------------------------------- context menu

func (e *Editor) contextMenu(x, y int) {
	i, w := e.windowAt(x, y)
	if w == nil {
		return
	}
	e.win = i
	if y != w.Y {
		p := e.posAt(w, x, y)
		// Right-clicking outside the selection moves the cursor there and
		// drops a VS Code style selection; inside keeps it.
		inside := false
		if e.hasSelHere() {
			s, en, t := e.normBlock(e.Buf())
			switch t {
			case BlockLine:
				inside = p.Line >= s.Line && p.Line <= en.Line
			case BlockColumn:
				v := e.visCol(e.Buf().Line(p.Line), p.Col)
				inside = p.Line >= s.Line && p.Line <= en.Line && v >= s.Col && v <= en.Col
			default:
				inside = !p.Less(s) && !en.Less(p)
			}
		}
		if !inside {
			e.setCursor(p)
			if e.vscode() {
				e.Block = Block{}
			}
		}
	}
	e.selActive = false
	e.ensureVisible()
	items := e.contextItems()
	if it := e.PopupMenu(x, y, items); it != nil {
		e.snapshotRestoreLine()
		if it.Fn != nil {
			e.runBinding(Binding{Fn: it.Fn})
		} else {
			e.dispatch(Binding{Cmd: it.Cmd})
		}
	}
}

// pathAtCursor returns a file path under the cursor if one exists on disk.
func (e *Editor) pathAtCursor() string {
	line := e.line()
	c := min(e.Cursor().Col, len(line))
	isPath := func(r rune) bool {
		return !unicode.IsSpace(r) && !strings.ContainsRune(`"'<>()[]{},;`+"`", r)
	}
	a, z := c, c
	for a > 0 && isPath(line[a-1]) {
		a--
	}
	for z < len(line) && isPath(line[z]) {
		z++
	}
	tok := strings.TrimRight(string(line[a:z]), ".:")
	if i := strings.Index(tok, ":"); i > 1 { // file.go:12 → file.go
		tok = tok[:i]
	}
	if tok == "" {
		return ""
	}
	tok = expandHome(tok)
	cands := []string{tok}
	if !filepath.IsAbs(tok) && e.Buf().Filename != "" {
		cands = append([]string{filepath.Join(filepath.Dir(e.Buf().Filename), tok)}, cands...)
	}
	for _, p := range cands {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			abs, _ := filepath.Abs(p)
			return abs
		}
	}
	return ""
}

func (e *Editor) wordAtCursor() string {
	line := e.line()
	c := min(e.Cursor().Col, len(line))
	a, z := c, c
	for a > 0 && isWordChar(line[a-1]) {
		a--
	}
	for z < len(line) && isWordChar(line[z]) {
		z++
	}
	return string(line[a:z])
}

func (e *Editor) contextItems() []*MenuItem {
	sel := e.hasSelHere()
	b := e.Buf()
	it := func(label, cmd string, disabled bool) *MenuItem {
		return &MenuItem{Label: label, Cmd: cmd, Disabled: disabled}
	}
	sep := &MenuItem{Sep: true}
	var items []*MenuItem
	if sel {
		items = append(items,
			it("Cu&t", "Cut", false),
			it("&Copy", "Copy", false),
			it("&Paste", "Paste", e.ScrapType == BlockNone),
			it("&Delete", "DeleteBlock", false),
		)
	} else {
		items = append(items,
			it("Cu&t line", "Cut", false),
			it("&Copy line", "Copy", false),
			it("&Paste", "Paste", e.ScrapType == BlockNone),
			it("&Delete line", "DelLine", false),
		)
	}
	items = append(items, sep,
		it("Select &word", "SelectWordNext", e.wordAtCursor() == ""),
		it("Select &line", "SelectLine", false),
		it("Select &all", "SelectAll", false),
		sep,
		it("&Undo", "Undo", len(b.undo) == 0),
		it("&Redo", "Redo", len(b.redo) == 0),
		sep,
	)
	if w := e.wordAtCursor(); w != "" {
		label := w
		if len([]rune(label)) > 20 {
			label = string([]rune(label)[:19]) + "…"
		}
		items = append(items, &MenuItem{Label: "&Find \"" + label + "\"", Fn: func() {
			e.find = findState{pattern: w, opts: "W", valid: true}
			e.doFind(true)
		}})
	}
	items = append(items,
		it("Find...", "QuickFind", false),
		it("&Go to line...", "GotoLine", false),
		sep,
		it("Toggle co&mment", "ToggleComment", false),
		it("&Indent", "ShiftRightTab", false),
		it("&Outdent", "ShiftLeftTab", false),
	)
	if sel {
		items = append(items, it("&Sort lines", "SortBlock", false))
	}
	if p := e.pathAtCursor(); p != "" {
		items = append(items, sep, &MenuItem{Label: "Op&en " + filepath.Base(p), Fn: func() {
			e.rememberPos()
			if err := e.OpenFile(p); err != nil {
				e.Error("%v", err)
			}
		}})
	}
	return items
}

// PopupMenu shows items in a box at (x, y) and returns the chosen item or
// nil. It works with both keyboard and mouse.
func (e *Editor) PopupMenu(x, y int, items []*MenuItem) *MenuItem {
	if e.screen == nil || len(items) == 0 {
		return nil
	}
	width := 0
	for _, it := range items {
		_, l := hotkey(it.Label)
		width = max(width, len([]rune(l))+len([]rune(e.itemKey(it)))+4)
	}
	width += 2
	h := len(items) + 2
	bx, by := x, y+1
	if bx+width > e.W {
		bx = max(0, e.W-width)
	}
	if by+h > e.H {
		by = max(0, y-h)
		if by+h > e.H {
			by = max(0, e.H-h)
		}
	}
	selectable := func(i int) bool { return !items[i].Sep && !items[i].Disabled }
	sel := -1
	for i := range items {
		if selectable(i) {
			sel = i
			break
		}
	}
	move := func(d int) {
		for n := 0; n < len(items); n++ {
			sel = (sel + d + len(items)) % len(items)
			if selectable(sel) {
				return
			}
		}
	}
	draw := func() { e.drawMenuBox(bx, by, width, items, sel) }
	e.pushOverlay(draw)
	defer e.popOverlay()
	var buttons tcell.ButtonMask = tcell.Button2 // the click that opened us
	for {
		e.drawAll()
		ev := e.nextEvent()
		if ev == nil {
			return nil
		}
		switch t := ev.(type) {
		case *tcell.EventMouse:
			mx, my := t.Position()
			b := t.Buttons() & (tcell.Button1 | tcell.Button2 | tcell.Button3)
			pressed := b &^ buttons
			released := buttons &^ b
			buttons = b
			idx := my - by - 1
			in := mx >= bx && mx < bx+width && idx >= 0 && idx < len(items)
			if in && selectable(idx) {
				sel = idx
			}
			if pressed != 0 && !in {
				return nil
			}
			// Choose on release (so press-drag-release works) or on a click.
			if (released != 0 || pressed&tcell.Button1 != 0) && in && selectable(idx) {
				if released != 0 || pressed != 0 {
					return items[idx]
				}
			}
		case *tcell.EventKey:
			switch KeyName(t) {
			case "Escape":
				return nil
			case "Up", "Ctrl-E":
				move(-1)
			case "Down", "Ctrl-X":
				move(1)
			case "Enter":
				if sel >= 0 {
					return items[sel]
				}
			default:
				if t.Key() == tcell.KeyRune {
					r := unicode.ToUpper(t.Rune())
					for i, it := range items {
						if hk, _ := hotkey(it.Label); hk == r && selectable(i) {
							return it
						}
					}
				}
			}
		}
	}
}

// drawMenuBox draws a drop-down/popup menu box with items.
func (e *Editor) drawMenuBox(x, y, width int, items []*MenuItem, sel int) {
	e.drawBox(x, y, width, len(items)+2, "", e.Theme.Menu)
	for i, it := range items {
		yy := y + 1 + i
		if it.Sep {
			e.screen.SetContent(x, yy, '╟', nil, e.Theme.Menu)
			e.fill(x+1, yy, width-2, '─', e.Theme.Menu)
			e.screen.SetContent(x+width-1, yy, '╢', nil, e.Theme.Menu)
			continue
		}
		base, hot := e.Theme.Menu, e.Theme.MenuItemHot
		if it.Disabled {
			base, hot = e.Theme.MenuDisabled, e.Theme.MenuDisabled
		} else if i == sel {
			base, hot = e.Theme.MenuSel, e.Theme.MenuSelHot
		}
		e.fill(x+1, yy, width-2, ' ', base)
		hk, l := hotkey(it.Label)
		if it.Check != nil && it.Check() {
			e.put(x+1, yy, "√", base)
		}
		done := false
		for k, r := range []rune(l) {
			s := base
			if !done && hk != 0 && unicode.ToUpper(r) == hk {
				s = hot
				done = true
			}
			e.screen.SetContent(x+2+k, yy, r, nil, s)
		}
		key := e.itemKey(it)
		e.put(x+width-2-len([]rune(key)), yy, key, base)
	}
	e.screen.HideCursor()
}
