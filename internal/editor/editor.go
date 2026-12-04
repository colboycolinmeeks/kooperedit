// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package editor

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/gdamore/tcell/v2"
)

type BlockType int

const (
	BlockNone BlockType = iota
	BlockChar
	BlockLine
	BlockColumn
)

func (t BlockType) String() string {
	return [...]string{"none", "char", "line", "column"}[t]
}

// Block is the single marked block (QEdit has one block at a time, which may
// live in any buffer).
type Block struct {
	Type       BlockType
	Buf        *Buffer
	Start, End Pos
	Open       bool // still being extended by cursor movement
}

type Options struct {
	Keymap      string `json:"keymap"` // "qedit" or "vscode"
	Insert      bool   `json:"insert"`
	AutoIndent  bool   `json:"autoIndent"`
	WordWrap    bool   `json:"wordWrap"`
	RightMargin int    `json:"rightMargin"`
	LeftMargin  int    `json:"leftMargin"`
	TabWidth    int    `json:"tabWidth"`
	ExpandTabs  bool   `json:"expandTabs"`
	ShowEOF     bool   `json:"showEOF"`
	Backups     bool   `json:"backups"`
	PrintDevice string `json:"printCommand"`
	EscMenu     bool   `json:"escMenu"`
	LineNumbers bool   `json:"lineNumbers"`
	Mouse       bool   `json:"mouse"`
	// ScriptTimeout stops a script that runs longer than this many seconds
	// (time spent waiting in prompts doesn't count). 0 = no limit.
	ScriptTimeout int `json:"scriptTimeout"`
}

type Window struct {
	Buf        *Buffer
	Cursor     Pos
	Top, Left  int
	desiredVis int
	Y, H       int // screen rows including the window's status line
	X, Wd      int // screen columns (Wd = width)
	savedPos   Pos // QEdit "PrevPosition"
	zoomed     bool
}

// Binding is what a key does: run a named command or a script function.
type Binding struct {
	Cmd string
	Fn  func()
}

type killEntry struct {
	text  string
	lines bool
}

type macroKey struct {
	Key  tcell.Key
	Rune rune
	Mod  tcell.ModMask
}

type Editor struct {
	screen tcell.Screen
	W, H   int

	Buffers []*Buffer
	Windows []*Window
	win     int // active window index

	Opt   Options
	Theme Theme
	Block Block

	Scrap     string
	ScrapType BlockType

	kill []killEntry

	keymap   map[string]Binding
	prefixes map[string]bool
	pending  string

	commands map[string]*Command

	message string
	msgErr  bool
	quit    bool

	// macros
	macros     map[string][]macroKey
	recording  bool
	recordKey  string
	recordBuf  []macroKey
	playQueue  []macroKey
	inPlayback bool

	history  map[string][]string
	find     findState
	marks    map[int]markPos
	overlays []func()

	restoreLine    int
	restoreLineBuf *Buffer
	restoreText    string

	menus  []*Menu
	script *Script

	keyHooks  []func(key string) bool
	saveHooks []func(name string)
	openHooks []func(name string)

	literalNext bool

	// selections (shift/mouse) and mouse state
	selAnchor Pos
	selActive bool
	selBuf    *Buffer
	mouse     mouseState
	userBinds []userBind
	cmdStart  int
	clipR     int
	ws        workspace
}

type markPos struct {
	buf *Buffer
	pos Pos
}

func New(screen tcell.Screen) *Editor {
	e := &Editor{
		screen: screen,
		Opt: Options{
			Insert: true, AutoIndent: true, RightMargin: 72, TabWidth: 8,
			ExpandTabs: true, ShowEOF: true, PrintDevice: "lpr", EscMenu: true, LineNumbers: true,
			Keymap: KeymapQEdit, Mouse: true, ScriptTimeout: 30,
		},
		Theme:    DefaultTheme(),
		keymap:   map[string]Binding{},
		prefixes: map[string]bool{},
		commands: map[string]*Command{},
		macros:   map[string][]macroKey{},
		history:  map[string][]string{},
		marks:    map[int]markPos{},
	}
	e.registerCommands()
	e.registerSelectionCommands()
	e.registerWorkspaceCommands()
	e.addCmd("EscMenu", "Escape: open the pull down menus", func(e *Editor) {
		if e.Opt.EscMenu {
			e.MenuLoop(0)
		}
	})
	e.buildMenus()
	e.registerMenuCommands()
	e.SetKeymap(KeymapQEdit)
	if screen != nil {
		e.W, e.H = screen.Size()
	}
	return e
}

// ---- accessors ----

func (e *Editor) Win() *Window         { return e.Windows[e.win] }
func (e *Editor) Buf() *Buffer         { return e.Win().Buf }
func (e *Editor) Cursor() Pos          { return e.Win().Cursor }
func (e *Editor) line() []rune         { return e.Buf().Line(e.Cursor().Line) }
func (e *Editor) Quit()                { e.quit = true }
func (e *Editor) Screen() tcell.Screen { return e.screen }

func (e *Editor) Message(format string, a ...any) {
	e.message = fmt.Sprintf(format, a...)
	e.msgErr = false
}

// StatusMessage is the text currently shown on the status line, if any.
func (e *Editor) StatusMessage() string { return e.message }

func (e *Editor) Error(format string, a ...any) {
	e.message = fmt.Sprintf(format, a...)
	e.msgErr = true
	if e.screen != nil {
		e.screen.Beep()
	}
}

// ---- file/buffer management ----

// OpenFile loads (or switches to) a file and shows it in the active window.
func (e *Editor) OpenFile(name string) error {
	abs, _ := filepath.Abs(name)
	for _, b := range e.Buffers {
		if b.Filename == abs {
			e.showBuffer(b)
			return nil
		}
	}
	b, isNew, err := LoadBuffer(name)
	if err != nil {
		return err
	}
	e.Buffers = append(e.Buffers, b)
	e.showBuffer(b)
	if isNew {
		e.Message("New file: %s", b.Filename)
	}
	for _, h := range e.openHooks {
		h(b.Filename)
	}
	return nil
}

func (e *Editor) showBuffer(b *Buffer) {
	if len(e.Windows) == 0 {
		e.Windows = []*Window{{Buf: b, desiredVis: -1}}
		e.win = 0
		e.layout()
		return
	}
	w := e.Win()
	if w.Buf == b {
		return
	}
	// Try to restore the position from another window showing this buffer.
	w.Buf = b
	w.Cursor, w.Top, w.Left = Pos{}, 0, 0
	for _, o := range e.Windows {
		if o != w && o.Buf == b {
			w.Cursor, w.Top, w.Left = o.Cursor, o.Top, o.Left
		}
	}
	if p, ok := bufPositions[b]; ok {
		w.Cursor, w.Top = p.pos, p.top
	}
	w.desiredVis = -1
}

type savedBufPos struct {
	pos Pos
	top int
}

var bufPositions = map[*Buffer]savedBufPos{}

func (e *Editor) rememberPos() {
	if len(e.Windows) == 0 {
		return
	}
	w := e.Win()
	bufPositions[w.Buf] = savedBufPos{w.Cursor, w.Top}
}

func (e *Editor) bufIndex(b *Buffer) int {
	for i, x := range e.Buffers {
		if x == b {
			return i
		}
	}
	return -1
}

// closeBuffer removes a buffer from the ring. Returns false if it was the last.
func (e *Editor) closeBuffer(b *Buffer) bool {
	i := e.bufIndex(b)
	if i < 0 {
		return len(e.Buffers) > 0
	}
	e.Buffers = append(e.Buffers[:i], e.Buffers[i+1:]...)
	delete(bufPositions, b)
	if e.Block.Buf == b {
		e.Block = Block{}
	}
	if len(e.Buffers) == 0 {
		return false
	}
	next := e.Buffers[i%len(e.Buffers)]
	for _, w := range e.Windows {
		if w.Buf == b {
			w.Buf = next
			w.Cursor, w.Top, w.Left = Pos{}, 0, 0
			if p, ok := bufPositions[next]; ok {
				w.Cursor, w.Top = p.pos, p.top
			}
		}
	}
	return true
}

// ---- layout ----

func (e *Editor) layout() {
	if e.screen != nil {
		e.W, e.H = e.screen.Size()
	}
	n := len(e.Windows)
	if n == 0 {
		return
	}
	for _, w := range e.Windows {
		w.X, w.Wd = 0, e.W
	}
	for _, w := range e.Windows {
		if w.zoomed {
			for _, o := range e.Windows {
				o.Y, o.H = 0, 0
			}
			w.Y, w.H = 0, e.H
			return
		}
	}
	if e.ws.active && e.layoutWorkspace() {
		return
	}
	avail := e.H
	each := avail / n
	y := 0
	for i, w := range e.Windows {
		h := each
		if i == n-1 {
			h = avail - y
		}
		w.Y, w.H = y, h
		y += h
	}
}

// width is the window's width in columns.
func (w *Window) width(e *Editor) int {
	if w.Wd <= 0 {
		return e.W
	}
	return w.Wd
}

// textRows is the number of text rows in a window (excluding its status line).
func (w *Window) textRows() int {
	if w.H-1 < 1 {
		return 1
	}
	return w.H - 1
}

// ---- tab/visual column helpers ----

func (e *Editor) tabw() int {
	if e.Opt.TabWidth < 1 {
		return 8
	}
	return e.Opt.TabWidth
}

// visCol returns the screen column of rune index idx in line.
func (e *Editor) visCol(line []rune, idx int) int {
	v := 0
	tw := e.tabw()
	for i := 0; i < idx; i++ {
		if i < len(line) && line[i] == '\t' {
			v += tw - v%tw
		} else {
			v++
		}
	}
	return v
}

// idxForVis returns the rune index displayed at visual column vis.
func (e *Editor) idxForVis(line []rune, vis int) int {
	v := 0
	tw := e.tabw()
	for i, r := range line {
		w := 1
		if r == '\t' {
			w = tw - v%tw
		}
		if v+w > vis {
			return i
		}
		v += w
	}
	return len(line) + (vis - v)
}

func (e *Editor) cursorVis() int {
	return e.visCol(e.line(), e.Cursor().Col)
}

// ---- cursor helpers ----

func (e *Editor) setCursor(p Pos) {
	w := e.Win()
	n := w.Buf.LineCount()
	if p.Line < 0 {
		p.Line = 0
	}
	if p.Line >= n {
		p.Line = n - 1
	}
	if p.Col < 0 {
		p.Col = 0
	}
	w.Cursor = p
	w.desiredVis = -1
}

// moveVertical moves the cursor to line keeping the visual column.
func (e *Editor) moveVertical(line int) {
	w := e.Win()
	if w.desiredVis < 0 {
		w.desiredVis = e.cursorVis()
	}
	dv := w.desiredVis
	if line < 0 {
		line = 0
	}
	if line >= w.Buf.LineCount() {
		line = w.Buf.LineCount() - 1
	}
	col := e.idxForVis(w.Buf.Line(line), dv)
	if e.vscode() { // no virtual space past end of line
		col = min(col, len(w.Buf.Line(line)))
	}
	w.Cursor = Pos{line, col}
	w.desiredVis = dv
}

func (e *Editor) ensureVisible() {
	for _, w := range e.Windows {
		e.ensureVisibleWin(w)
	}
}

func (e *Editor) ensureVisibleWin(w *Window) {
	rows := w.textRows()
	if w.Cursor.Line >= w.Buf.LineCount() {
		w.Cursor.Line = w.Buf.LineCount() - 1
	}
	if w.Cursor.Line < w.Top {
		w.Top = w.Cursor.Line
	}
	if w.Cursor.Line >= w.Top+rows {
		w.Top = w.Cursor.Line - rows + 1
	}
	if w.Top < 0 {
		w.Top = 0
	}
	vis := e.visCol(w.Buf.Line(w.Cursor.Line), w.Cursor.Col)
	if vis < w.Left {
		w.Left = vis
	}
	if tw := w.width(e) - e.gutter(w); tw > 0 && vis >= w.Left+tw {
		w.Left = vis - tw + 1
	}
}

// ---- edit grouping ----

func (e *Editor) begin(kind string) { e.Buf().BeginGroup(kind, e.Cursor()) }
func (e *Editor) end()              { e.Buf().EndGroup(e.Cursor()) }

// edit wraps fn in an undo group.
func (e *Editor) edit(kind string, fn func()) {
	if e.Buf().ReadOnly {
		e.Error("This pane is read-only")
		return
	}
	e.begin(kind)
	fn()
	e.end()
	e.fixupAfterEdit()
}

// fixupAfterEdit clamps cursors of other windows showing the same buffer.
func (e *Editor) fixupAfterEdit() {
	b := e.Buf()
	for _, w := range e.Windows {
		if w.Buf == b && w.Cursor.Line >= b.LineCount() {
			w.Cursor.Line = b.LineCount() - 1
		}
	}
	if e.Block.Buf == b {
		if e.Block.Start.Line >= b.LineCount() || e.Block.End.Line >= b.LineCount() {
			e.Block = Block{}
		}
	}
}

func (e *Editor) pushKill(text string, lines bool) {
	if text == "" {
		return
	}
	e.kill = append(e.kill, killEntry{text, lines})
	if len(e.kill) > 50 {
		e.kill = e.kill[1:]
	}
}

// ---- event loop ----

// nextEvent returns the next input event, taking macro playback into account.
func (e *Editor) nextEvent() tcell.Event {
	for {
		if len(e.playQueue) > 0 {
			k := e.playQueue[0]
			e.playQueue = e.playQueue[1:]
			if len(e.playQueue) == 0 {
				defer func() { e.inPlayback = false }()
			}
			return tcell.NewEventKey(k.Key, k.Rune, k.Mod)
		}
		if e.script != nil {
			// Waiting for the user doesn't count towards a script's time limit.
			e.script.pause()
		}
		ev := e.screen.PollEvent()
		if e.script != nil {
			e.script.resume()
		}
		if ev == nil {
			e.quit = true
			return nil
		}
		switch t := ev.(type) {
		case *tcell.EventResize:
			e.screen.Sync()
			e.layout()
			e.ensureVisible()
			e.drawAll()
			continue
		case *tcell.EventKey:
			if e.recording {
				e.recordBuf = append(e.recordBuf, macroKey{t.Key(), t.Rune(), t.Modifiers()})
			}
		}
		return ev
	}
}

// Run is the main loop.
func (e *Editor) Run() {
	e.layout()
	for !e.quit {
		e.ensureVisible()
		e.drawAll()
		ev := e.nextEvent()
		if ev == nil {
			break
		}
		switch t := ev.(type) {
		case *tcell.EventKey:
			e.HandleKey(t)
		case *tcell.EventMouse:
			e.HandleMouse(t)
		case *tcell.EventPaste:
			if t.Start() {
				e.readPaste()
				e.afterCommand()
			}
		}
	}
	e.SaveSettings()
}

// HandleKey dispatches one key event.
func (e *Editor) HandleKey(ev *tcell.EventKey) {
	if e.message != "" && e.pending == "" {
		e.message = ""
	}
	matchHL = nil
	if e.pending == "" {
		e.cmdStart = len(e.recordBuf) - 1
	}
	e.snapshotRestoreLine()
	if e.literalNext {
		e.literalNext = false
		r := ev.Rune()
		if ev.Key() != tcell.KeyRune {
			r = rune(ev.Key())
			if ev.Key() >= tcell.KeyCtrlA && ev.Key() <= tcell.KeyCtrlZ {
				r = rune(ev.Key())
			}
		}
		e.typeChar(r)
		e.afterCommand()
		return
	}
	var name string
	if e.pending != "" {
		name = e.pending + " " + secondKeyName(ev)
		e.pending = ""
		e.message = ""
	} else {
		name = KeyName(ev)
		if e.prefixes[name] {
			if _, bound := e.keymap[name]; !bound {
				e.pending = name
				e.Message("%s ", strings.Replace(name, "Ctrl-", "^", 1))
				return
			}
		}
	}
	for i := len(e.keyHooks) - 1; i >= 0; i-- {
		if e.keyHooks[i](name) {
			e.afterCommand()
			return
		}
	}
	if m, ok := e.macros[name]; ok && !e.recording {
		e.playMacro(m)
		return
	}
	if c, ok := wsKeys[name]; ok && e.ws.active {
		e.dispatch(Binding{Cmd: c})
		e.afterCommand()
		return
	}
	if b, ok := e.keymap[name]; ok {
		e.dispatch(b)
		e.afterCommand()
		return
	}
	if ev.Key() == tcell.KeyRune && ev.Modifiers()&tcell.ModAlt == 0 {
		e.typeChar(ev.Rune())
		e.afterCommand()
		return
	}
	if name != "" && strings.Contains(name, " ") {
		e.Error("Key %s is not assigned", name)
	}
}

func (e *Editor) runBinding(b Binding) {
	defer func() {
		if r := recover(); r != nil {
			e.Error("Error: %v", r)
		}
	}()
	if b.Fn != nil {
		b.Fn()
		return
	}
	e.Exec(b.Cmd)
}

// Exec runs a named command.
func (e *Editor) Exec(name string) bool {
	c, ok := e.commands[strings.ToLower(name)]
	if !ok {
		e.Error("Unknown command: %s", name)
		return false
	}
	c.Fn(e)
	return true
}

func (e *Editor) afterCommand() {
	if len(e.Windows) == 0 {
		return
	}
	if e.Block.Open && e.Block.Buf == e.Buf() {
		c := e.Cursor()
		if e.Block.Type == BlockColumn {
			c.Col = e.cursorVis()
		}
		e.Block.End = c
	}
	e.ensureVisible()
}

// snapshotRestoreLine keeps a copy of the cursor line as it was when the
// cursor arrived on it, for RestoreLine (Ctrl-Q L).
func (e *Editor) snapshotRestoreLine() {
	if len(e.Windows) == 0 {
		return
	}
	c := e.Cursor()
	if c.Line != e.restoreLine || e.Buf() != e.restoreLineBuf {
		e.restoreLine = c.Line
		e.restoreLineBuf = e.Buf()
		e.restoreText = string(e.line())
	}
}

// ---- typing ----

func (e *Editor) typeChar(r rune) {
	w := e.Win()
	e.edit("type", func() {
		if e.vscode() && e.hasSelHere() {
			e.deleteBlockText()
			e.Block = Block{}
			e.selActive = false
			w.Cursor = e.clampCol(w.Cursor)
		}
		c := w.Cursor
		line := w.Buf.Line(c.Line)
		if !e.Opt.Insert && c.Col < len(line) {
			w.Buf.Delete(c, Pos{c.Line, c.Col + 1})
		}
		w.Cursor = w.Buf.Insert(c, string(r))
		w.desiredVis = -1
		if e.Opt.WordWrap && r != ' ' && e.cursorVis() > e.Opt.RightMargin {
			e.wrapCurrentLine()
		}
	})
}

// wrapCurrentLine moves the word that overflows the right margin to a new line.
func (e *Editor) wrapCurrentLine() {
	w := e.Win()
	c := w.Cursor
	line := w.Buf.Line(c.Line)
	// Find break: last space at or before right margin.
	brk := -1
	for i := len(line) - 1; i > 0; i-- {
		if line[i] == ' ' && e.visCol(line, i) <= e.Opt.RightMargin {
			brk = i
			break
		}
	}
	if brk <= 0 {
		return
	}
	start := brk
	for start > 0 && line[start-1] == ' ' {
		start--
	}
	if start == 0 {
		return
	}
	indent := e.wrapIndent(line)
	w.Buf.Delete(Pos{c.Line, start}, Pos{c.Line, brk + 1})
	w.Buf.Insert(Pos{c.Line, start}, "\n"+indent)
	moved := brk + 1 - start
	if c.Col >= brk+1 {
		w.Cursor = Pos{c.Line + 1, len([]rune(indent)) + c.Col - start - moved}
	}
}

func (e *Editor) wrapIndent(line []rune) string {
	if e.Opt.AutoIndent {
		return string(leadingWS(line))
	}
	if e.Opt.LeftMargin > 0 {
		return strings.Repeat(" ", e.Opt.LeftMargin)
	}
	return ""
}

func leadingWS(line []rune) []rune {
	i := 0
	for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
		i++
	}
	return line[:i]
}

func isWordChar(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

// ---- prompts used by commands: implemented in ui.go ----

func expandHome(p string) string {
	if strings.HasPrefix(p, "~") {
		if h, err := os.UserHomeDir(); err == nil {
			return filepath.Join(h, p[1:])
		}
	}
	return p
}

func hasWild(s string) bool { return strings.ContainsAny(s, "*?[") }

// EditSpec loads a file, or shows a pick list for wildcards/directories.
func (e *Editor) EditSpec(spec string) bool { return e.editSpec(spec) }

// GotoLine moves the cursor to 1-based line n and centers it.
func (e *Editor) GotoLine(n int) {
	e.setCursor(Pos{n - 1, 0})
	e.ensureVisible()
	e.Exec("MakeCtrOfScreen")
}
