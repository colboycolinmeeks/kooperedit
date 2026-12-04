// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package editor

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func (e *Editor) registerBlockCommands() {
	e.addCmd("MarkCharacter", "Mark character block", func(e *Editor) { e.markBlock(BlockChar) })
	e.addCmd("MarkLine", "Mark line block", func(e *Editor) { e.markBlock(BlockLine) })
	e.addCmd("MarkColumn", "Mark column block", func(e *Editor) { e.markBlock(BlockColumn) })
	e.addCmd("MarkBlockBegin", "Mark beginning of block", func(e *Editor) {
		c := e.Cursor()
		if e.Block.Buf != e.Buf() || e.Block.Type != BlockChar {
			e.Block = Block{Type: BlockChar, Buf: e.Buf(), Start: c, End: c}
			return
		}
		e.Block.Start = c
		e.Block.Open = false
	})
	e.addCmd("MarkBlockEnd", "Mark end of block", func(e *Editor) {
		c := e.Cursor()
		end := e.prevPos(c)
		if e.Block.Buf != e.Buf() || e.Block.Type != BlockChar {
			e.Block = Block{Type: BlockChar, Buf: e.Buf(), Start: c, End: end}
			return
		}
		e.Block.End = end
		e.Block.Open = false
	})
	e.addCmd("MarkWord", "Mark word at cursor", func(e *Editor) {
		c := e.Cursor()
		line := e.line()
		s, en := min(c.Col, len(line)), min(c.Col, len(line))
		for s > 0 && isWordChar(line[s-1]) {
			s--
		}
		for en < len(line) && isWordChar(line[en]) {
			en++
		}
		if s == en {
			e.Error("Not on a word")
			return
		}
		e.Block = Block{Type: BlockChar, Buf: e.Buf(), Start: Pos{c.Line, s}, End: Pos{c.Line, en - 1}}
	})
	e.addCmd("MarkAll", "Mark the whole file as a line block", func(e *Editor) {
		e.Block = Block{Type: BlockLine, Buf: e.Buf(), Start: Pos{0, 0}, End: Pos{e.Buf().LineCount() - 1, 0}}
	})
	e.addCmd("UnmarkBlock", "Unmark block", func(e *Editor) { e.Block = Block{} })
	e.addCmd("GotoBlockBeg", "Cursor to beginning of block", func(e *Editor) { e.gotoBlock(true) })
	e.addCmd("GotoBlockEnd", "Cursor to end of block", func(e *Editor) { e.gotoBlock(false) })
	e.addCmd("CopyBlock", "Copy block to cursor", func(e *Editor) { e.copyBlock(false) })
	e.addCmd("MoveBlock", "Move block to cursor", func(e *Editor) { e.copyBlock(true) })
	e.addCmd("DeleteBlock", "Delete block", func(e *Editor) {
		if !e.needBlock(true) {
			return
		}
		e.edit("", func() {
			txt, lines := e.deleteBlockText()
			e.pushKill(txt, lines)
		})
		e.Block = Block{}
	})
	e.addCmd("FillBlock", "Fill block with a character", func(e *Editor) {
		if !e.needBlock(true) {
			return
		}
		s, ok := e.Prompt("Fill block with:", "", "fill")
		if !ok || s == "" {
			return
		}
		fc := []rune(s)[0]
		e.transformBlock(func(t string) string {
			r := []rune(t)
			for i := range r {
				if r[i] != '\n' {
					r[i] = fc
				}
			}
			return string(r)
		})
	})
	e.addCmd("ShiftLeft", "Shift block (or line) left", func(e *Editor) { e.shiftLines(-1) })
	e.addCmd("ShiftRight", "Shift block (or line) right", func(e *Editor) { e.shiftLines(1) })
	e.addCmd("ShiftLeftTab", "Shift block (or line) left one tab stop", func(e *Editor) { e.shiftLines(-e.tabw()) })
	e.addCmd("ShiftRightTab", "Shift block (or line) right one tab stop", func(e *Editor) { e.shiftLines(e.tabw()) })
	e.addCmd("SortBlock", "Sort lines in block (ascending)", func(e *Editor) { e.sortBlock(false) })
	e.addCmd("SortBlockDesc", "Sort lines in block (descending)", func(e *Editor) { e.sortBlock(true) })
	e.addCmd("WriteBlock", "Write block to a file", cmdWriteBlock)
	e.addCmd("ReadBlock", "Read a file into the text as a block", cmdReadBlock)
	e.addCmd("Copy", "Copy block (or line) to scrap buffer", func(e *Editor) { e.toScrap(false) })
	e.addCmd("Cut", "Cut block (or line) to scrap buffer", func(e *Editor) { e.toScrap(true) })
	e.addCmd("Paste", "Paste scrap buffer at cursor", func(e *Editor) { e.paste(false) })
	e.addCmd("PasteOver", "Paste scrap buffer, overwriting text", func(e *Editor) { e.paste(true) })
}

func (e *Editor) markBlock(t BlockType) {
	c := e.Cursor()
	if t == BlockColumn {
		c.Col = e.cursorVis()
	}
	b := &e.Block
	if b.Open && b.Type == t && b.Buf == e.Buf() {
		b.End = c
		b.Open = false
		return
	}
	if b.Open && b.Buf == e.Buf() && b.Type != t {
		// Change block type while marking (QEdit allows this).
		if t == BlockColumn {
			b.Start.Col = e.visCol(e.Buf().Line(b.Start.Line), b.Start.Col)
		} else if b.Type == BlockColumn {
			b.Start.Col = e.idxForVis(e.Buf().Line(b.Start.Line), b.Start.Col)
		}
		b.Type = t
		b.End = c
		return
	}
	*b = Block{Type: t, Buf: e.Buf(), Start: c, End: c, Open: true}
}

// prevPos returns the position before p (newline of previous line at col 0).
func (e *Editor) prevPos(p Pos) Pos {
	if p.Col > 0 {
		return Pos{p.Line, p.Col - 1}
	}
	if p.Line == 0 {
		return p
	}
	return Pos{p.Line - 1, len(e.Buf().Line(p.Line - 1))}
}

func (e *Editor) needBlock(inCurrent bool) bool {
	if e.Block.Type == BlockNone {
		e.Error("No block marked")
		return false
	}
	if inCurrent && e.Block.Buf != e.Buf() {
		e.Error("Block is not in this file")
		return false
	}
	if e.bufIndex(e.Block.Buf) < 0 {
		e.Block = Block{}
		e.Error("No block marked")
		return false
	}
	return true
}

func (e *Editor) gotoBlock(begin bool) {
	if !e.needBlock(false) {
		return
	}
	s, en, t := e.normBlock(e.Block.Buf)
	e.rememberPos()
	e.showBuffer(e.Block.Buf)
	p := s
	if !begin {
		p = en
	}
	if t == BlockColumn {
		p.Col = e.idxForVis(e.Block.Buf.Line(p.Line), p.Col)
	}
	if t == BlockLine {
		p.Col = e.Cursor().Col
	}
	e.savePos()
	e.setCursor(p)
}

// charRange returns [start, endExclusive) for a char block.
func (e *Editor) charRange(b *Buffer, s, en Pos) (Pos, Pos) {
	line := b.Line(en.Line)
	if en.Col < len(line) {
		return s, Pos{en.Line, en.Col + 1}
	}
	if en.Line < b.LineCount()-1 {
		return s, Pos{en.Line + 1, 0}
	}
	return s, Pos{en.Line, len(line)}
}

// colSpan returns the rune index range in line covering visual cols [c1,c2].
func (e *Editor) colSpan(line []rune, c1, c2 int) (int, int) {
	i1 := min(e.idxForVis(line, c1), len(line))
	i2 := min(e.idxForVis(line, c2+1), len(line))
	return i1, i2
}

// blockText returns the block's text. Line blocks end with "\n"; column
// blocks are rectangular (lines padded to the block width).
func (e *Editor) blockText() (string, BlockType, bool) {
	if e.Block.Type == BlockNone || e.bufIndex(e.Block.Buf) < 0 {
		return "", BlockNone, false
	}
	b := e.Block.Buf
	s, en, t := e.normBlock(b)
	switch t {
	case BlockChar:
		a, z := e.charRange(b, s, en)
		return b.GetText(a, z), t, true
	case BlockLine:
		var sb strings.Builder
		for i := s.Line; i <= en.Line; i++ {
			sb.WriteString(string(b.Line(i)))
			sb.WriteByte('\n')
		}
		return sb.String(), t, true
	case BlockColumn:
		width := en.Col - s.Col + 1
		var rows []string
		for i := s.Line; i <= en.Line; i++ {
			line := b.Line(i)
			i1, i2 := e.colSpan(line, s.Col, en.Col)
			seg := string(line[i1:i2])
			if pad := width - len([]rune(seg)); pad > 0 {
				seg += strings.Repeat(" ", pad)
			}
			rows = append(rows, seg)
		}
		return strings.Join(rows, "\n"), t, true
	}
	return "", BlockNone, false
}

// deleteBlockText removes the block from its buffer and returns the text.
func (e *Editor) deleteBlockText() (string, bool) {
	b := e.Block.Buf
	s, en, t := e.normBlock(b)
	switch t {
	case BlockChar:
		a, z := e.charRange(b, s, en)
		txt := b.Delete(a, z)
		if b == e.Buf() {
			e.setCursor(a)
		}
		return txt, false
	case BlockLine:
		txt := b.DeleteLines(s.Line, en.Line)
		if b == e.Buf() {
			e.setCursor(Pos{min(s.Line, b.LineCount()-1), e.Cursor().Col})
		}
		return txt, true
	case BlockColumn:
		var rows []string
		for i := s.Line; i <= en.Line; i++ {
			line := b.Line(i)
			i1, i2 := e.colSpan(line, s.Col, en.Col)
			rows = append(rows, b.Delete(Pos{i, i1}, Pos{i, i2}))
		}
		if b == e.Buf() {
			e.setCursor(Pos{s.Line, e.idxForVis(b.Line(s.Line), s.Col)})
		}
		return strings.Join(rows, "\n"), false
	}
	return "", false
}

// insertLines inserts text (ending in "\n") before line n.
func insertLines(b *Buffer, n int, text string) {
	if n < b.LineCount() {
		b.Insert(Pos{n, 0}, text)
		return
	}
	last := b.LineCount() - 1
	b.Insert(Pos{last, len(b.Line(last))}, "\n"+strings.TrimSuffix(text, "\n"))
}

// insertColumn inserts rectangular text with its top-left at visual column vis.
func (e *Editor) insertColumn(b *Buffer, line, vis int, text string, overwrite bool) {
	rows := strings.Split(text, "\n")
	for k, r := range rows {
		ln := line + k
		if ln >= b.LineCount() {
			last := b.LineCount() - 1
			b.Insert(Pos{last, len(b.Line(last))}, "\n")
		}
		l := b.Line(ln)
		idx := e.idxForVis(l, vis)
		if overwrite {
			i2 := min(e.idxForVis(l, vis+len([]rune(r))), len(l))
			if idx < len(l) {
				b.Delete(Pos{ln, idx}, Pos{ln, i2})
			}
		}
		b.Insert(Pos{ln, idx}, r)
	}
}

// insertTyped inserts text of the given block type at the cursor and marks
// it as the new block.
func (e *Editor) insertTyped(text string, t BlockType, overwrite bool) {
	b := e.Buf()
	c := e.Cursor()
	switch t {
	case BlockLine:
		n := strings.Count(text, "\n")
		insertLines(b, c.Line+1, text)
		e.Block = Block{Type: BlockLine, Buf: b, Start: Pos{c.Line + 1, 0}, End: Pos{c.Line + n, 0}}
	case BlockColumn:
		vis := e.cursorVis()
		rows := strings.Split(text, "\n")
		e.insertColumn(b, c.Line, vis, text, overwrite)
		w := 0
		for _, r := range rows {
			w = max(w, len([]rune(r)))
		}
		e.Block = Block{Type: BlockColumn, Buf: b, Start: Pos{c.Line, vis}, End: Pos{c.Line + len(rows) - 1, vis + max(0, w-1)}}
	default:
		if overwrite {
			n := min(len([]rune(text)), max(0, len(e.line())-c.Col))
			if !strings.Contains(text, "\n") && n > 0 {
				b.Delete(c, Pos{c.Line, c.Col + n})
			}
		}
		if c.Col > len(e.line()) {
			b.Insert(Pos{c.Line, len(e.line())}, strings.Repeat(" ", c.Col-len(e.line())))
		}
		end := b.Insert(c, text)
		e.Block = Block{Type: BlockChar, Buf: b, Start: c, End: e.prevPos(end)}
	}
}

func (e *Editor) copyBlock(move bool) {
	if !e.needBlock(false) {
		return
	}
	text, t, _ := e.blockText()
	src := e.Block.Buf
	b := e.Buf()
	c := e.Cursor()
	if move && src == b {
		s, en, _ := e.normBlock(b)
		inside := false
		switch t {
		case BlockLine:
			inside = c.Line >= s.Line && c.Line < en.Line
		case BlockColumn:
			v := e.cursorVis()
			inside = c.Line >= s.Line && c.Line <= en.Line && v > s.Col && v <= en.Col
		case BlockChar:
			a, z := e.charRange(b, s, en)
			inside = a.Less(c) && c.Less(z)
		}
		if inside {
			e.Error("Can't move a block into itself")
			return
		}
	}
	e.edit("", func() {
		if !move {
			e.insertTyped(text, t, false)
			return
		}
		if src != b {
			src.BeginGroup("", Pos{})
			e.deleteBlockText()
			src.EndGroup(Pos{})
			e.insertTyped(text, t, false)
			return
		}
		// Same buffer: delete first, then adjust the destination.
		s, en, _ := e.normBlock(b)
		dest := c
		switch t {
		case BlockLine:
			n := en.Line - s.Line + 1
			b.DeleteLines(s.Line, en.Line)
			if dest.Line > en.Line {
				dest.Line -= n
			} else if dest.Line >= s.Line {
				dest.Line = s.Line - 1
			}
			if dest.Line < -1 {
				dest.Line = -1
			}
			e.Win().Cursor = dest
			if dest.Line < 0 {
				// Insert at very top.
				insertLines(b, 0, text)
				n2 := strings.Count(text, "\n")
				e.Block = Block{Type: BlockLine, Buf: b, Start: Pos{0, 0}, End: Pos{n2 - 1, 0}}
				e.Win().Cursor = Pos{0, c.Col}
				return
			}
			e.insertTyped(text, t, false)
		case BlockColumn:
			vis := e.cursorVis()
			e.deleteBlockText()
			if c.Line >= s.Line && c.Line <= en.Line && vis > en.Col {
				vis -= en.Col - s.Col + 1
			}
			e.Win().Cursor = Pos{c.Line, e.idxForVis(b.Line(c.Line), vis)}
			e.insertTyped(text, t, false)
		default:
			if c.Col > len(e.line()) {
				b.Insert(Pos{c.Line, len(e.line())}, strings.Repeat(" ", c.Col-len(e.line())))
			}
			a, z := e.charRange(b, s, en)
			do := offsetOf(b, c)
			so, eo := offsetOf(b, a), offsetOf(b, z)
			b.Delete(a, z)
			if do >= eo {
				do -= eo - so
			}
			e.Win().Cursor = posOf(b, do)
			e.insertTyped(text, t, false)
		}
	})
	e.setCursor(e.Cursor())
}

func offsetOf(b *Buffer, p Pos) int {
	o := 0
	for i := 0; i < p.Line && i < b.LineCount(); i++ {
		o += len(b.Line(i)) + 1
	}
	return o + p.Col
}

func posOf(b *Buffer, off int) Pos {
	for i := 0; i < b.LineCount(); i++ {
		l := len(b.Line(i))
		if off <= l {
			return Pos{i, off}
		}
		off -= l + 1
	}
	last := b.LineCount() - 1
	return Pos{last, len(b.Line(last))}
}

// transformBlock replaces the block text with f(text) keeping the block.
func (e *Editor) transformBlock(f func(string) string) {
	if !e.needBlock(true) {
		return
	}
	b := e.Buf()
	s, en, t := e.normBlock(b)
	cur := e.Cursor()
	e.edit("", func() {
		switch t {
		case BlockLine:
			end := Pos{en.Line, len(b.Line(en.Line))}
			old := b.GetText(Pos{s.Line, 0}, end)
			nt := f(old)
			if nt != old {
				b.Delete(Pos{s.Line, 0}, end)
				b.Insert(Pos{s.Line, 0}, nt)
				e.Block.Start, e.Block.End = Pos{s.Line, 0}, Pos{s.Line + strings.Count(nt, "\n"), 0}
			}
		case BlockColumn:
			for i := s.Line; i <= en.Line; i++ {
				line := b.Line(i)
				i1, i2 := e.colSpan(line, s.Col, en.Col)
				old := b.Delete(Pos{i, i1}, Pos{i, i2})
				b.Insert(Pos{i, i1}, f(old))
			}
		case BlockChar:
			a, z := e.charRange(b, s, en)
			old := b.Delete(a, z)
			b.Insert(a, f(old))
		}
	})
	e.setCursor(cur)
}

func (e *Editor) blockLines() (int, int) {
	if e.Block.Type != BlockNone && e.Block.Buf == e.Buf() {
		s, en, _ := e.normBlock(e.Buf())
		return s.Line, en.Line
	}
	return e.Cursor().Line, e.Cursor().Line
}

func (e *Editor) shiftLines(n int) {
	from, to := e.blockLines()
	b := e.Buf()
	e.edit("", func() {
		for i := from; i <= to; i++ {
			line := b.Line(i)
			if len(line) == 0 {
				continue
			}
			if n > 0 {
				b.Insert(Pos{i, 0}, strings.Repeat(" ", n))
			} else {
				ws := 0
				for ws < len(line) && ws < -n && line[ws] == ' ' {
					ws++
				}
				if ws == 0 && len(line) > 0 && line[0] == '\t' {
					ws = 1
				}
				if ws > 0 {
					b.Delete(Pos{i, 0}, Pos{i, ws})
				}
			}
		}
	})
}

func (e *Editor) sortBlock(desc bool) {
	if !e.needBlock(true) {
		return
	}
	b := e.Buf()
	s, en, t := e.normBlock(b)
	type row struct {
		key, text string
	}
	var rows []row
	for i := s.Line; i <= en.Line; i++ {
		line := b.Line(i)
		key := string(line)
		if t == BlockColumn {
			i1, i2 := e.colSpan(line, s.Col, en.Col)
			key = string(line[i1:i2])
		}
		rows = append(rows, row{strings.ToLower(key), string(line)})
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if desc {
			return rows[i].key > rows[j].key
		}
		return rows[i].key < rows[j].key
	})
	e.edit("", func() {
		for k, r := range rows {
			b.ReplaceLine(s.Line+k, r.text)
		}
	})
}

func cmdWriteBlock(e *Editor) {
	text, t, ok := e.blockText()
	if !ok {
		text = e.Buf().Text()
		t = BlockLine
	}
	if t != BlockLine && !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	name, ok2 := e.Prompt("Write block to file:", "", "file")
	if !ok2 || name == "" {
		return
	}
	name = expandHome(name)
	flag := os.O_CREATE | os.O_WRONLY | os.O_TRUNC
	if _, err := os.Stat(name); err == nil {
		switch e.Ask("File exists: Overwrite, Append, or Cancel? ", "OAC") {
		case 'O':
		case 'A':
			flag = os.O_CREATE | os.O_WRONLY | os.O_APPEND
		default:
			return
		}
	}
	f, err := os.OpenFile(name, flag, 0o644)
	if err != nil {
		e.Error("%v", err)
		return
	}
	defer f.Close()
	if _, err := f.WriteString(text); err != nil {
		e.Error("%v", err)
		return
	}
	e.Message("Block written to %s", filepath.Base(name))
}

func cmdReadBlock(e *Editor) {
	names := e.promptFile("File to read (Enter to browse):")
	if len(names) == 0 {
		return
	}
	name := e.resolveSpec(names[0])
	if name == "" {
		return
	}
	data, err := os.ReadFile(name)
	if err != nil {
		e.Error("%v", err)
		return
	}
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	e.edit("", func() { e.insertTyped(text, BlockLine, false) })
}

func isDir(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

func (e *Editor) toScrap(cut bool) {
	hadSel := e.hasSelHere()
	if !hadSel {
		// No block: use the current line (QEdit behaviour).
		e.Block = Block{Type: BlockLine, Buf: e.Buf(), Start: e.Cursor(), End: e.Cursor()}
	}
	text, t, _ := e.blockText()
	e.Scrap, e.ScrapType = text, t
	if e.screen != nil {
		// Also put it on the system clipboard (OSC 52), where supported.
		e.screen.SetClipboard([]byte(text))
	}
	if cut {
		e.edit("", func() { e.deleteBlockText() })
		e.Block = Block{}
		e.Message("Cut to scrap")
	} else {
		if !e.vscode() || !hadSel {
			e.Block = Block{} // VS Code keeps the selection after copying
		}
		e.Message("Copied to scrap")
	}
}

func (e *Editor) paste(over bool) {
	if e.ScrapType == BlockNone {
		e.Error("Scrap buffer is empty")
		return
	}
	cur := e.Cursor()
	if e.vscode() && !over {
		switch e.ScrapType {
		case BlockLine:
			// VS Code pastes whole lines above the cursor line.
			n := strings.Count(e.Scrap, "\n")
			e.edit("", func() { insertLines(e.Buf(), cur.Line, e.Scrap) })
			e.Block = Block{}
			e.setCursor(Pos{cur.Line + n, cur.Col})
			return
		case BlockChar:
			// ...and leaves the cursor after pasted text.
			e.Block = Block{}
			e.edit("", func() {
				e.Win().Cursor = e.Buf().Insert(e.clampCol(cur), e.Scrap)
			})
			e.Win().desiredVis = -1
			return
		}
	}
	e.edit("", func() { e.insertTyped(e.Scrap, e.ScrapType, over) })
	e.Block = Block{}
	if e.ScrapType == BlockLine {
		e.setCursor(Pos{cur.Line + 1, cur.Col})
	} else {
		e.setCursor(cur)
	}
}
