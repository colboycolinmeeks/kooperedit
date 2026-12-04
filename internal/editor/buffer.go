// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package editor

import (
	"bufio"
	"bytes"
	"os"
	"path/filepath"
	"strings"
)

// Pos is a position in a buffer: Line and Col are 0-based rune indices.
type Pos struct{ Line, Col int }

func (p Pos) Less(q Pos) bool {
	return p.Line < q.Line || (p.Line == q.Line && p.Col < q.Col)
}

// undoOp records one primitive edit. Insert ops are undone by deleting the
// inserted span, delete ops by re-inserting the removed text.
type undoOp struct {
	insert bool
	start  Pos
	end    Pos // only for inserts
	text   string
}

type undoGroup struct {
	ops       []undoOp
	cursor    Pos // cursor before the group
	cursorEnd Pos // cursor after the group (for redo)
	kind      string
}

// Buffer holds the text of one file.
type Buffer struct {
	Lines    [][]rune
	Filename string
	Title    string // shown when there is no filename, e.g. "[Output]"
	ReadOnly bool   // edits are refused (except internal ones)
	internal bool   // set while the editor itself writes a read-only buffer
	Modified bool
	CRLF     bool

	undo      []*undoGroup
	redo      []*undoGroup
	cur       *undoGroup // group being built
	inUndo    bool
	lastKind  string
	savePoint int // len(undo) at last save, -1 when unknown
	depth     int // nesting of BeginGroup calls
}

func NewBuffer(name string) *Buffer {
	return &Buffer{Lines: [][]rune{{}}, Filename: name}
}

// LoadBuffer reads a file. A missing file yields an empty buffer flagged as new.
func LoadBuffer(name string) (*Buffer, bool, error) {
	abs, err := filepath.Abs(name)
	if err == nil {
		name = abs
	}
	b := NewBuffer(name)
	data, err := os.ReadFile(name)
	if err != nil {
		if os.IsNotExist(err) {
			return b, true, nil
		}
		return nil, false, err
	}
	b.SetText(string(data))
	b.CRLF = bytes.Contains(data, []byte("\r\n"))
	b.Modified = false
	return b, false, nil
}

// SetText replaces content without recording undo.
func (b *Buffer) SetText(s string) {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	parts := strings.Split(s, "\n")
	// A trailing newline doesn't create an extra empty line.
	if len(parts) > 1 && parts[len(parts)-1] == "" {
		parts = parts[:len(parts)-1]
	}
	b.Lines = make([][]rune, len(parts))
	for i, p := range parts {
		b.Lines[i] = []rune(p)
	}
	if len(b.Lines) == 0 {
		b.Lines = [][]rune{{}}
	}
	b.undo, b.redo, b.cur = nil, nil, nil
	b.savePoint = 0
}

func (b *Buffer) Text() string {
	var sb strings.Builder
	nl := "\n"
	if b.CRLF {
		nl = "\r\n"
	}
	for _, l := range b.Lines {
		sb.WriteString(string(l))
		sb.WriteString(nl)
	}
	return sb.String()
}

func (b *Buffer) Save(name string) error {
	if name == "" {
		name = b.Filename
	}
	tmp := name + ".kq~"
	// An existing file's permissions are kept. The temporary copy starts
	// owner-only, so a private file is never readable by others while it
	// is being written; a new file gets the usual permissions (umask).
	orig, statErr := os.Stat(name)
	perm := os.FileMode(0o666)
	if statErr == nil {
		perm = 0o600
	}
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, perm)
	if err != nil {
		return err
	}
	if statErr == nil {
		if err := f.Chmod(0o600); err != nil { // tmp may be left over from a crash
			f.Close()
			os.Remove(tmp)
			return err
		}
	}
	w := bufio.NewWriter(f)
	if _, err := w.WriteString(b.Text()); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := w.Flush(); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	f.Close()
	if statErr == nil {
		os.Chmod(tmp, orig.Mode().Perm())
	}
	if err := os.Rename(tmp, name); err != nil {
		os.Remove(tmp)
		return err
	}
	if name == b.Filename {
		b.Modified = false
		b.savePoint = len(b.undo)
	}
	return nil
}

func (b *Buffer) LineCount() int { return len(b.Lines) }

func (b *Buffer) Line(n int) []rune {
	if n < 0 || n >= len(b.Lines) {
		return nil
	}
	return b.Lines[n]
}

// ---- undo grouping ----

// BeginGroup starts a new undo group unless kind matches the previous group
// (used to merge consecutive typing).
func (b *Buffer) BeginGroup(kind string, cursor Pos) {
	if b.inUndo {
		return
	}
	b.depth++
	if b.depth > 1 {
		return
	}
	if kind != "" && kind == b.lastKind && len(b.undo) > 0 && b.cur == nil {
		b.cur = b.undo[len(b.undo)-1]
		b.undo = b.undo[:len(b.undo)-1]
		return
	}
	b.cur = &undoGroup{cursor: cursor, kind: kind}
}

func (b *Buffer) EndGroup(cursor Pos) {
	if b.inUndo {
		return
	}
	if b.depth > 0 {
		b.depth--
	}
	if b.depth > 0 {
		return
	}
	if b.cur == nil {
		return
	}
	g := b.cur
	b.cur = nil
	if len(g.ops) == 0 {
		return
	}
	g.cursorEnd = cursor
	b.undo = append(b.undo, g)
	if len(b.undo) > 5000 {
		b.undo = b.undo[1:]
		b.savePoint--
	}
	b.lastKind = g.kind
}

// BreakMerge prevents the next group from merging with the previous one.
func (b *Buffer) BreakMerge() { b.lastKind = "" }

func (b *Buffer) record(op undoOp) {
	if b.inUndo {
		return
	}
	b.Modified = true
	b.redo = nil
	if b.cur == nil {
		// Edit outside an explicit group: make it its own group.
		b.undo = append(b.undo, &undoGroup{ops: []undoOp{op}, cursor: op.start, cursorEnd: op.start})
		b.lastKind = ""
		return
	}
	b.cur.ops = append(b.cur.ops, op)
}

func (b *Buffer) Undo() (Pos, bool) {
	if len(b.undo) == 0 {
		return Pos{}, false
	}
	g := b.undo[len(b.undo)-1]
	b.undo = b.undo[:len(b.undo)-1]
	b.inUndo = true
	for i := len(g.ops) - 1; i >= 0; i-- {
		op := g.ops[i]
		if op.insert {
			b.Delete(op.start, op.end)
		} else {
			b.Insert(op.start, op.text)
		}
	}
	b.inUndo = false
	b.redo = append(b.redo, g)
	b.lastKind = ""
	b.Modified = len(b.undo) != b.savePoint
	return g.cursor, true
}

func (b *Buffer) Redo() (Pos, bool) {
	if len(b.redo) == 0 {
		return Pos{}, false
	}
	g := b.redo[len(b.redo)-1]
	b.redo = b.redo[:len(b.redo)-1]
	b.inUndo = true
	for _, op := range g.ops {
		if op.insert {
			b.Insert(op.start, op.text)
		} else {
			b.Delete(op.start, b.endOf(op.start, op.text))
		}
	}
	b.inUndo = false
	b.undo = append(b.undo, g)
	b.lastKind = ""
	b.Modified = len(b.undo) != b.savePoint
	return g.cursorEnd, true
}

func (b *Buffer) endOf(start Pos, text string) Pos {
	nl := strings.Count(text, "\n")
	if nl == 0 {
		return Pos{start.Line, start.Col + len([]rune(text))}
	}
	last := text[strings.LastIndex(text, "\n")+1:]
	return Pos{start.Line + nl, len([]rune(last))}
}

// ---- primitive edits: everything goes through Insert and Delete ----

// Insert puts text at p, padding with spaces if p is past end of line.
// Returns the position just after the inserted text.
func (b *Buffer) Insert(p Pos, text string) Pos {
	if text == "" || (b.ReadOnly && !b.internal) {
		return p
	}
	for p.Line >= len(b.Lines) {
		// Appending past EOF: add empty lines (recorded as an insert of newlines).
		last := len(b.Lines) - 1
		b.Insert(Pos{last, len(b.Lines[last])}, "\n")
	}
	line := b.Lines[p.Line]
	if p.Col > len(line) {
		text = strings.Repeat(" ", p.Col-len(line)) + text
		p.Col = len(line)
	}
	parts := strings.Split(text, "\n")
	head := append([]rune{}, line[:p.Col]...)
	tail := append([]rune{}, line[p.Col:]...)
	var end Pos
	if len(parts) == 1 {
		nl := append(head, []rune(parts[0])...)
		end = Pos{p.Line, len(nl)}
		b.Lines[p.Line] = append(nl, tail...)
	} else {
		newLines := make([][]rune, len(parts))
		newLines[0] = append(head, []rune(parts[0])...)
		for i := 1; i < len(parts)-1; i++ {
			newLines[i] = []rune(parts[i])
		}
		lastPart := []rune(parts[len(parts)-1])
		end = Pos{p.Line + len(parts) - 1, len(lastPart)}
		newLines[len(parts)-1] = append(lastPart, tail...)
		rest := append([][]rune{}, b.Lines[p.Line+1:]...)
		b.Lines = append(append(b.Lines[:p.Line], newLines...), rest...)
	}
	b.record(undoOp{insert: true, start: p, end: end, text: text})
	return end
}

// Delete removes [a,b) and returns the removed text.
func (b *Buffer) Delete(a, e Pos) string {
	if b.ReadOnly && !b.internal {
		return ""
	}
	if e.Less(a) {
		a, e = e, a
	}
	if a.Line >= len(b.Lines) {
		return ""
	}
	if e.Line >= len(b.Lines) {
		e = Pos{len(b.Lines) - 1, len(b.Lines[len(b.Lines)-1])}
	}
	if a.Col > len(b.Lines[a.Line]) {
		if a.Line == e.Line {
			return ""
		}
		// Pad so joining puts following text at the right column... QEdit
		// joins at end of text, so simply clamp.
		a.Col = len(b.Lines[a.Line])
	}
	if e.Col > len(b.Lines[e.Line]) {
		e.Col = len(b.Lines[e.Line])
	}
	if a == e {
		return ""
	}
	var removed string
	if a.Line == e.Line {
		line := b.Lines[a.Line]
		removed = string(line[a.Col:e.Col])
		b.Lines[a.Line] = append(append([]rune{}, line[:a.Col]...), line[e.Col:]...)
	} else {
		var sb strings.Builder
		sb.WriteString(string(b.Lines[a.Line][a.Col:]))
		for i := a.Line + 1; i < e.Line; i++ {
			sb.WriteByte('\n')
			sb.WriteString(string(b.Lines[i]))
		}
		sb.WriteByte('\n')
		sb.WriteString(string(b.Lines[e.Line][:e.Col]))
		removed = sb.String()
		joined := append(append([]rune{}, b.Lines[a.Line][:a.Col]...), b.Lines[e.Line][e.Col:]...)
		b.Lines = append(append(b.Lines[:a.Line], joined), b.Lines[e.Line+1:]...)
	}
	b.record(undoOp{insert: false, start: a, text: removed})
	return removed
}

// GetText returns the text in [a,e) without modifying the buffer.
func (b *Buffer) GetText(a, e Pos) string {
	if e.Less(a) {
		a, e = e, a
	}
	clamp := func(p Pos) Pos {
		if p.Line >= len(b.Lines) {
			p.Line = len(b.Lines) - 1
			p.Col = len(b.Lines[p.Line])
		}
		if p.Col > len(b.Lines[p.Line]) {
			p.Col = len(b.Lines[p.Line])
		}
		return p
	}
	a, e = clamp(a), clamp(e)
	if a.Line == e.Line {
		return string(b.Lines[a.Line][a.Col:e.Col])
	}
	var sb strings.Builder
	sb.WriteString(string(b.Lines[a.Line][a.Col:]))
	for i := a.Line + 1; i < e.Line; i++ {
		sb.WriteByte('\n')
		sb.WriteString(string(b.Lines[i]))
	}
	sb.WriteByte('\n')
	sb.WriteString(string(b.Lines[e.Line][:e.Col]))
	return sb.String()
}

// ReplaceLine replaces the whole content of line n.
func (b *Buffer) ReplaceLine(n int, text string) {
	if n < 0 || n >= len(b.Lines) {
		return
	}
	if string(b.Lines[n]) == text {
		return
	}
	b.Delete(Pos{n, 0}, Pos{n, len(b.Lines[n])})
	b.Insert(Pos{n, 0}, text)
}

// DeleteLines removes whole lines [from, to] and returns their text (with
// trailing newline per line).
func (b *Buffer) DeleteLines(from, to int) string {
	if from < 0 {
		from = 0
	}
	if to >= len(b.Lines) {
		to = len(b.Lines) - 1
	}
	if from > to {
		return ""
	}
	if to+1 < len(b.Lines) {
		return b.Delete(Pos{from, 0}, Pos{to + 1, 0})
	}
	// Deleting through the last line.
	if from == 0 {
		s := b.Delete(Pos{0, 0}, Pos{to, len(b.Lines[to])})
		return s + "\n"
	}
	s := b.Delete(Pos{from - 1, len(b.Lines[from-1])}, Pos{to, len(b.Lines[to])})
	return strings.TrimPrefix(s, "\n") + "\n"
}
