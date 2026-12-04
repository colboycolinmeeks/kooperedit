// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package editor

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gdamore/tcell/v2"
)

// clipR, when set, is the right edge for put/fill (used while drawing a
// window that doesn't span the whole screen).
func (e *Editor) right() int {
	if e.clipR > 0 {
		return e.clipR
	}
	return e.W
}

func (e *Editor) put(x, y int, s string, style tcell.Style) int {
	for _, r := range s {
		if x >= e.right() {
			break
		}
		if x >= 0 {
			e.screen.SetContent(x, y, r, nil, style)
		}
		x++
	}
	return x
}

func (e *Editor) fill(x, y, w int, r rune, style tcell.Style) {
	for i := 0; i < w; i++ {
		if x+i >= 0 && x+i < e.right() {
			e.screen.SetContent(x+i, y, r, nil, style)
		}
	}
}

func (e *Editor) drawAll() {
	if e.screen == nil {
		return
	}
	e.W, e.H = e.screen.Size()
	e.screen.HideCursor()
	for y := 0; y < e.H; y++ {
		e.fill(0, y, e.W, ' ', e.Theme.Text)
	}
	for i, w := range e.Windows {
		if w.H > 0 {
			e.drawWindow(w, i == e.win)
		}
	}
	if len(e.overlays) == 0 && len(e.Windows) > 0 {
		w := e.Win()
		vis := e.visCol(w.Buf.Line(w.Cursor.Line), w.Cursor.Col)
		x, y := w.X+e.gutter(w)+vis-w.Left, w.Y+1+w.Cursor.Line-w.Top
		e.screen.ShowCursor(x, y)
		// The cursor is drawn in the same white as the text so it stands out
		// on the blue background (set as RGB: it's an OSC colour, not a
		// palette slot, so colour schemes don't affect it).
		if e.Opt.Insert {
			e.screen.SetCursorStyle(tcell.CursorStyleSteadyUnderline, cursorWhite)
		} else {
			e.screen.SetCursorStyle(tcell.CursorStyleSteadyBlock, cursorWhite)
		}
	}
	if len(e.Windows) == 0 {
		e.drawSplash()
	}
	e.drawWorkspaceFrame()
	for _, o := range e.overlays {
		o()
	}
	e.screen.Show()
}

// drawSplash draws the opening screen shown before any file is loaded: the
// name, version and release, centred below the file prompt.
func (e *Editor) drawSplash() {
	keys := "Inside the editor: Esc menus · F1 help · Help → What's new"
	if e.vscode() {
		keys = "Inside the editor: F10 menus · Ctrl-K H help · Help → What's new"
	}
	lines := []struct {
		text  string
		style tcell.Style
	}{
		{"K o o p e r E d i t", e.Theme.BoxTitle},
		{"", e.Theme.Text},
		{"Version " + Version + " · " + ReleaseName(), e.Theme.HelpKey},
		{"", e.Theme.Text},
		{"A QEdit style text editor, scriptable in JavaScript", e.Theme.Text},
		{"", e.Theme.Text},
		{"Type file names, or press Enter to browse · Esc quits", e.Theme.Text},
		{keys, e.Theme.Text},
	}
	w := 0
	for _, l := range lines {
		w = max(w, len([]rune(l.text)))
	}
	w += 6
	h := len(lines) + 2
	if w > e.W || h > e.H-6 {
		// Too small for the box: just the version on the bottom line.
		s := "KooperEdit " + Version
		e.put(max(0, (e.W-len(s))/2), e.H-1, s, e.Theme.Text)
		return
	}
	x := (e.W - w) / 2
	y := max(6, (e.H-h)/2+1)
	e.drawBox(x, y, w, h, "", e.Theme.Text)
	for i, l := range lines {
		n := len([]rune(l.text))
		e.put(x+(w-n)/2, y+1+i, l.text, l.style)
	}
}

func (e *Editor) statusText(w *Window, active bool) string {
	c := w.Cursor
	vis := e.visCol(w.Buf.Line(c.Line), c.Col)
	flags := []string{}
	if active {
		if e.Opt.Insert {
			flags = append(flags, "Insert")
		} else {
			flags = append(flags, "      ")
		}
		if e.Opt.AutoIndent {
			flags = append(flags, "Indent")
		} else {
			flags = append(flags, "      ")
		}
		if e.Opt.WordWrap {
			flags = append(flags, "Wrap")
		} else {
			flags = append(flags, "    ")
		}
		if e.recording {
			flags = append(flags, "RecMacro")
		}
	}
	mod := " "
	if w.Buf.Modified {
		mod = "*"
	}
	left := fmt.Sprintf(" L %-6d C %-4d %s ", c.Line+1, vis+1, strings.Join(flags, " "))
	if w.width(e) < 60 { // narrow pane: compact form
		left = fmt.Sprintf(" L %d C %d ", c.Line+1, vis+1)
	}
	name := w.Buf.Filename
	if name == "" {
		name = displayName(w.Buf)
	} else if rel, err := filepath.Rel(cwd(), name); err == nil && !strings.HasPrefix(rel, "..") {
		name = rel
	}
	label := e.wsLabel(w)
	if label != "" {
		label += " "
	}
	right := mod + " " + name + " "
	space := w.width(e) - len([]rune(left)) - len([]rune(label)) - len([]rune(right))
	if space < 1 {
		// Trim the filename from the left, keeping the label.
		rr := []rune(right)
		cut := 1 - space
		if cut+1 < len(rr) {
			right = "…" + string(rr[cut+1:])
		}
		space = 1
	}
	return left + strings.Repeat(" ", space) + label + right
}

func (e *Editor) drawWindow(w *Window, active bool) {
	e.clipR = w.X + w.width(e)
	defer func() { e.clipR = 0 }()
	style := e.Theme.Status
	if !active && len(e.Windows) > 1 {
		style = e.Theme.StatusDim
	}
	e.fill(w.X, w.Y, w.width(e), ' ', style)
	if active && e.message != "" {
		ms := e.Theme.Status
		if e.msgErr {
			ms = e.Theme.Error
			e.fill(w.X, w.Y, w.width(e), ' ', ms)
		}
		e.put(w.X+1, w.Y, e.message, ms)
	} else {
		e.put(w.X, w.Y, e.statusText(w, active), style)
	}

	rows := w.textRows()
	n := w.Buf.LineCount()
	g := e.gutter(w)
	for r := 0; r < rows && r+1 < w.H; r++ {
		y := w.Y + 1 + r
		ln := w.Top + r
		if ln < n {
			e.drawLine(w, ln, y)
			if g > 0 {
				ns := e.Theme.LineNumber
				if active && ln == w.Cursor.Line {
					ns = e.Theme.Text.Bold(true)
				}
				e.put(w.X, y, fmt.Sprintf("%*d ", g-1, ln+1), ns)
			}
		} else if ln == n && e.Opt.ShowEOF && !w.Buf.ReadOnly {
			for i, r := range []rune("<*** End of File ***>") {
				if x := i - w.Left; x >= 0 && g+x < w.width(e) {
					e.screen.SetContent(w.X+g+x, y, r, nil, e.Theme.EOF)
				}
			}
		}
	}
}

func (e *Editor) drawLine(w *Window, ln, y int) {
	line := w.Buf.Line(ln)
	tw := e.tabw()
	g := e.gutter(w)
	textW := w.width(e) - g
	g += w.X // screen x of the first text column
	bs, be, btype := e.normBlock(w.Buf)
	inBlock := func(idx, vis int) bool {
		switch btype {
		case BlockLine:
			return ln >= bs.Line && ln <= be.Line
		case BlockColumn:
			return ln >= bs.Line && ln <= be.Line && vis >= bs.Col && vis <= be.Col
		case BlockChar:
			p := Pos{ln, idx}
			return !p.Less(bs) && !be.Less(p)
		}
		return false
	}
	vis := 0
	for idx, r := range line {
		width := 1
		ch := r
		if r == '\t' {
			width = tw - vis%tw
			ch = ' '
		} else if r < 32 {
			ch = '@' + r
		}
		for k := 0; k < width; k++ {
			x := vis + k - w.Left
			if x >= textW {
				return
			}
			if x >= 0 {
				s := e.Theme.Text
				if inBlock(idx, vis+k) || (matchHL != nil && matchHL.buf == w.Buf && matchHL.line == ln && idx >= matchHL.s && idx < matchHL.e) {
					s = e.Theme.Block
				}
				if r < 32 && r != '\t' {
					s = s.Reverse(true)
				}
				e.screen.SetContent(g+x, y, ch, nil, s)
			}
		}
		vis += width
	}
	// Highlight beyond end of line for line and column blocks.
	if btype == BlockLine || btype == BlockColumn || btype == BlockChar {
		idx := len(line)
		for v := vis; v-w.Left < textW; v++ {
			x := v - w.Left
			in := false
			switch btype {
			case BlockLine:
				in = inBlock(0, v)
			case BlockColumn:
				in = inBlock(0, v)
			case BlockChar:
				in = v == vis && inBlock(idx, v) && ln < be.Line
			}
			if in && x >= 0 {
				e.screen.SetContent(g+x, y, ' ', nil, e.Theme.Block)
			}
			if btype == BlockChar && v > vis {
				break
			}
		}
	}
}

// normBlock returns the ordered block bounds if the block belongs to b.
func (e *Editor) normBlock(b *Buffer) (Pos, Pos, BlockType) {
	bl := e.Block
	if bl.Type == BlockNone || bl.Buf != b {
		return Pos{}, Pos{}, BlockNone
	}
	s, en := bl.Start, bl.End
	if bl.Type == BlockColumn {
		if s.Line > en.Line {
			s.Line, en.Line = en.Line, s.Line
		}
		if s.Col > en.Col {
			s.Col, en.Col = en.Col, s.Col
		}
		return s, en, bl.Type
	}
	if en.Less(s) {
		s, en = en, s
	}
	return s, en, bl.Type
}

// ---- generic box drawing for overlays ----

func (e *Editor) drawBox(x, y, w, h int, title string, style tcell.Style) {
	for row := 0; row < h; row++ {
		e.fill(x, y+row, w, ' ', style)
	}
	for i := 1; i < w-1; i++ {
		e.screen.SetContent(x+i, y, '═', nil, style)
		e.screen.SetContent(x+i, y+h-1, '═', nil, style)
	}
	for j := 1; j < h-1; j++ {
		e.screen.SetContent(x, y+j, '║', nil, style)
		e.screen.SetContent(x+w-1, y+j, '║', nil, style)
	}
	e.screen.SetContent(x, y, '╔', nil, style)
	e.screen.SetContent(x+w-1, y, '╗', nil, style)
	e.screen.SetContent(x, y+h-1, '╚', nil, style)
	e.screen.SetContent(x+w-1, y+h-1, '╝', nil, style)
	if title != "" {
		t := " " + title + " "
		if len([]rune(t)) > w-4 {
			t = string([]rune(t)[:max(0, w-4)])
		}
		e.put(x+2, y, t, e.Theme.BoxTitle)
	}
}

// gutter returns the width of the line number column (0 when hidden).
func (e *Editor) gutter(w *Window) int {
	if !e.Opt.LineNumbers || (e.ws.outBuf != nil && w.Buf == e.ws.outBuf) {
		return 0
	}
	return max(len(strconv.Itoa(w.Buf.LineCount())), 3) + 1
}

var cursorWhite = tcell.NewRGBColor(0xFF, 0xFF, 0xFF)
