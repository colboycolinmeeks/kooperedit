// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package editor

import (
	"fmt"
	"path/filepath"
	"strings"
)

// Selections made with Shift+movement keys or the mouse are ordinary
// character blocks anchored at selAnchor. In the VS Code keymap they behave
// like VS Code selections: typing, Backspace, Del, Enter and Paste replace
// them and plain cursor movement removes them. In the QEdit keymap the block
// persists, as QEdit blocks do.

const (
	KeymapQEdit  = "qedit"
	KeymapVSCode = "vscode"
)

func (e *Editor) vscode() bool { return e.Opt.Keymap == KeymapVSCode }

// hasSelHere reports whether a finished block exists in the current buffer.
func (e *Editor) hasSelHere() bool {
	return len(e.Windows) > 0 && e.Block.Type != BlockNone && e.Block.Buf == e.Buf() && !e.Block.Open
}

// clampCol limits p to the end of its line.
func (e *Editor) clampCol(p Pos) Pos {
	if l := len(e.Buf().Line(p.Line)); p.Col > l {
		p.Col = l
	}
	return p
}

// updateSel turns anchor..cursor into the block.
func (e *Editor) updateSel() {
	a, c := e.selAnchor, e.clampCol(e.Cursor())
	if a == c {
		e.Block = Block{}
		return
	}
	s, en := a, c
	if en.Less(s) {
		s, en = en, s
	}
	e.Block = Block{Type: BlockChar, Buf: e.Buf(), Start: s, End: e.prevPos(en)}
}

func (e *Editor) startSel() {
	if e.selActive && e.selBuf == e.Buf() {
		return
	}
	e.selAnchor = e.clampCol(e.Cursor())
	// Extending an existing shift/mouse selection from its far end.
	if e.hasSelHere() && e.Block.Type == BlockChar {
		s, en := e.Block.Start, e.nextPos(e.Block.End)
		c := e.clampCol(e.Cursor())
		if c == en {
			e.selAnchor = s
		} else if c == s {
			e.selAnchor = en
		}
	}
	e.selActive = true
	e.selBuf = e.Buf()
}

func (e *Editor) nextPos(p Pos) Pos {
	if p.Col < len(e.Buf().Line(p.Line)) || p.Line >= e.Buf().LineCount()-1 {
		return Pos{p.Line, p.Col + 1}
	}
	return Pos{p.Line + 1, 0}
}

func (e *Editor) selectMove(move string) {
	e.startSel()
	e.setCursor(e.clampCol(e.Cursor()))
	e.Exec(move)
	e.setCursor(e.clampCol(e.Cursor()))
	e.updateSel()
}

// charLeft/charRight move like VS Code: wrapping lines, no virtual space.
func (e *Editor) charLeft() {
	c := e.clampCol(e.Cursor())
	if c.Col > 0 {
		e.setCursor(Pos{c.Line, c.Col - 1})
	} else if c.Line > 0 {
		e.setCursor(Pos{c.Line - 1, len(e.Buf().Line(c.Line - 1))})
	}
}

func (e *Editor) charRight() {
	c := e.clampCol(e.Cursor())
	if c.Col < len(e.line()) {
		e.setCursor(Pos{c.Line, c.Col + 1})
	} else if c.Line < e.Buf().LineCount()-1 {
		e.setCursor(Pos{c.Line + 1, 0})
	}
}

// movementCmds clear a VS Code style selection when used without Shift.
var movementCmds = map[string]bool{
	"cursorup": true, "cursordown": true, "cursorleft": true, "cursorright": true, "charleft": true,
	"charright": true, "wordleft": true, "wordright": true, "begline": true, "endline": true,
	"homekey": true, "begfile": true, "endfile": true, "pageup": true, "pagedown": true,
	"topofscreen": true, "bottomofscreen": true, "gotoline": true, "prevposition": true,
}

// selKeepCmds don't end shift-selection extension.
var selKeepCmds = map[string]bool{
	"selectall": true, "selectline": true, "selectwordnext": true, "copy": true, "escclear": true,
}

// dispatch runs a binding, applying VS Code selection semantics.
func (e *Editor) dispatch(b Binding) {
	cmd := strings.ToLower(b.Cmd)
	if b.Fn == nil && e.vscode() && e.hasSelHere() {
		switch cmd {
		case "backspace", "delchar", "deleteblock":
			e.edit("", func() { e.deleteBlockText() })
			e.Block = Block{}
			e.selActive = false
			return
		case "creturn", "paste":
			e.begin("")
			e.deleteBlockText()
			e.Block = Block{}
			e.runBinding(b)
			e.end()
			e.selActive = false
			return
		}
	}
	e.runBinding(b)
	if b.Fn == nil && !strings.HasPrefix(cmd, "select") && !selKeepCmds[cmd] {
		e.selActive = false
		if e.vscode() && movementCmds[cmd] && !e.Block.Open {
			e.Block = Block{}
		}
	}
}

func (e *Editor) registerSelectionCommands() {
	pairs := [][3]string{
		{"SelectLeft", "CharLeft", "Extend selection left"},
		{"SelectRight", "CharRight", "Extend selection right"},
		{"SelectUp", "CursorUp", "Extend selection up"},
		{"SelectDown", "CursorDown", "Extend selection down"},
		{"SelectHome", "HomeKey", "Extend selection to start of line"},
		{"SelectEnd", "EndLine", "Extend selection to end of line"},
		{"SelectPageUp", "PageUp", "Extend selection a page up"},
		{"SelectPageDown", "PageDown", "Extend selection a page down"},
		{"SelectWordLeft", "WordLeft", "Extend selection a word left"},
		{"SelectWordRight", "WordRight", "Extend selection a word right"},
		{"SelectBegFile", "BegFile", "Extend selection to start of file"},
		{"SelectEndFile", "EndFile", "Extend selection to end of file"},
	}
	for _, p := range pairs {
		move := p[1]
		e.addCmd(p[0], p[2], func(e *Editor) { e.selectMove(move) })
	}
	e.addCmd("CharLeft", "Cursor left (wraps to previous line)", func(e *Editor) { e.charLeft() })
	e.addCmd("CharRight", "Cursor right (wraps to next line)", func(e *Editor) { e.charRight() })
	e.addCmd("SelectAll", "Select the whole file", func(e *Editor) {
		b := e.Buf()
		last := b.LineCount() - 1
		e.selAnchor = Pos{0, 0}
		e.selActive, e.selBuf = true, b
		e.setCursor(Pos{last, len(b.Line(last))})
		e.updateSel()
	})
	e.addCmd("SelectLine", "Select the cursor line (repeat to extend)", func(e *Editor) {
		c := e.Cursor()
		b := e.Buf()
		if e.hasSelHere() && e.Block.Type == BlockLine && e.Block.End.Line+1 == c.Line && c.Line < b.LineCount() {
			e.Block.End.Line = c.Line
		} else {
			e.Block = Block{Type: BlockLine, Buf: b, Start: Pos{c.Line, 0}, End: Pos{c.Line, 0}}
		}
		e.selActive = false
		e.setCursor(Pos{min(c.Line+1, b.LineCount()-1), 0})
		if c.Line == b.LineCount()-1 {
			e.setCursor(Pos{c.Line, len(b.Line(c.Line))})
		}
	})
	e.addCmd("SelectWordNext", "Select word, or the next occurrence of the selection", func(e *Editor) {
		if e.hasSelHere() && e.Block.Type == BlockChar && e.Block.Start.Line == e.Block.End.Line {
			word := e.Buf().GetText(e.Block.Start, e.nextPos(e.Block.End))
			re, _ := compileFind(word, "")
			from := e.nextPos(e.Block.End)
			ln, s, en, ok := e.findNext(re, from, false, 0, e.Buf().LineCount()-1)
			if !ok { // wrap around
				ln, s, en, ok = e.findNext(re, Pos{0, 0}, false, 0, e.Buf().LineCount()-1)
			}
			if ok {
				e.Block = Block{Type: BlockChar, Buf: e.Buf(), Start: Pos{ln, s}, End: Pos{ln, en - 1}}
				e.setCursor(Pos{ln, en})
			}
			return
		}
		e.Exec("MarkWord")
		if e.hasSelHere() {
			e.setCursor(e.nextPos(e.Block.End))
		}
	})
	e.addCmd("EscClear", "Clear the selection, or open the menus", func(e *Editor) {
		if e.hasSelHere() || e.Block.Open {
			e.Block = Block{}
			e.selActive = false
			return
		}
		e.MenuLoop(0)
	})
	e.addCmd("IndentOrTab", "Indent selected lines, or Tab", func(e *Editor) {
		if e.hasSelHere() && e.Block.Start.Line != e.Block.End.Line {
			e.Exec("ShiftRightTab")
			return
		}
		if e.vscode() && e.hasSelHere() {
			e.begin("")
			e.deleteBlockText()
			e.Block = Block{}
			e.Exec("Tab")
			e.end()
			return
		}
		e.Exec("Tab")
	})
	e.addCmd("Outdent", "Outdent selected lines (or the cursor line)", func(e *Editor) { e.Exec("ShiftLeftTab") })
	e.addCmd("MoveLineUp", "Move line (or selected lines) up", func(e *Editor) { e.moveLines(-1) })
	e.addCmd("MoveLineDown", "Move line (or selected lines) down", func(e *Editor) { e.moveLines(1) })
	e.addCmd("CopyLineUp", "Duplicate line (or selected lines) above", func(e *Editor) { e.copyLines(false) })
	e.addCmd("CopyLineDown", "Duplicate line (or selected lines) below", func(e *Editor) { e.copyLines(true) })
	e.addCmd("ToggleComment", "Comment/uncomment line or selected lines", cmdToggleComment)
	e.addCmd("QuickFind", "Find (case-insensitive, no options prompt)", func(e *Editor) {
		def := e.find.pattern
		if t, _, ok := e.blockText(); ok && e.hasSelHere() && !strings.Contains(t, "\n") {
			def = t
		}
		s, ok := e.Prompt("Find:", def, "find")
		if !ok || s == "" {
			return
		}
		e.find = findState{pattern: s, opts: "I", valid: true}
		e.selActive = false
		e.doFind(false)
	})
	e.addCmd("QuickReplace", "Replace (case-insensitive, asks at each match)", func(e *Editor) {
		s, ok := e.Prompt("Find:", e.find.pattern, "find")
		if !ok || s == "" {
			return
		}
		r, ok := e.Prompt("Replace with:", e.find.replace, "replace")
		if !ok {
			return
		}
		e.find = findState{pattern: s, replace: r, opts: "GI", replMode: true, valid: true}
		e.doFind(false)
	})
	e.addCmd("RepeatFindBack", "Find previous", func(e *Editor) {
		if !e.find.valid {
			e.Exec("Find")
			return
		}
		saved := e.find
		e.find.opts = strings.ReplaceAll(strings.ToUpper(e.find.opts), "G", "") + "B"
		e.find.replMode = false
		e.doFind(true)
		e.find = saved
	})
	e.addCmd("QuickOpen", "Open a file with the file explorer", func(e *Editor) {
		if p := e.BrowseFile("Open File", e.browseStartDir(), "*"); p != "" {
			e.rememberPos()
			if err := e.OpenFile(p); err != nil {
				e.Error("%v", err)
			}
		}
	})
	e.addCmd("UseVSCodeKeys", "Switch to the VS Code keyboard layout", func(e *Editor) {
		e.SetKeymap(KeymapVSCode)
		e.Message("VS Code keys active (F1 = command palette, F10 or Esc = menus)")
	})
	e.addCmd("UseQEditKeys", "Switch to the QEdit keyboard layout", func(e *Editor) {
		e.SetKeymap(KeymapQEdit)
		e.Message("QEdit keys active (F1 = help, Esc = menus)")
	})
}

// moveLines moves the block lines (or cursor line) up or down by one.
func (e *Editor) moveLines(d int) {
	b := e.Buf()
	from, to := e.blockLines()
	if (d < 0 && from == 0) || (d > 0 && to >= b.LineCount()-1) {
		return
	}
	c := e.Cursor()
	e.edit("", func() {
		if d < 0 {
			above := string(b.Line(from - 1))
			b.DeleteLines(from-1, from-1)
			insertLines(b, to, above+"\n")
		} else {
			below := string(b.Line(to + 1))
			b.DeleteLines(to+1, to+1)
			insertLines(b, from, below+"\n")
		}
	})
	if e.hasSelHere() {
		e.Block.Start.Line += d
		e.Block.End.Line += d
		e.selAnchor.Line += d
	}
	e.setCursor(Pos{c.Line + d, c.Col})
}

func (e *Editor) copyLines(down bool) {
	b := e.Buf()
	from, to := e.blockLines()
	var sb strings.Builder
	for i := from; i <= to; i++ {
		sb.WriteString(string(b.Line(i)))
		sb.WriteByte('\n')
	}
	n := to - from + 1
	c := e.Cursor()
	e.edit("", func() { insertLines(b, to+1, sb.String()) })
	if down {
		if e.hasSelHere() {
			e.Block.Start.Line += n
			e.Block.End.Line += n
			e.selAnchor.Line += n
		}
		e.setCursor(Pos{c.Line + n, c.Col})
	} else {
		e.setCursor(c)
	}
}

var commentPrefixes = map[string]string{
	".go": "//", ".c": "//", ".h": "//", ".cc": "//", ".cpp": "//", ".hpp": "//", ".cs": "//",
	".java": "//", ".js": "//", ".mjs": "//", ".ts": "//", ".tsx": "//", ".jsx": "//", ".rs": "//",
	".swift": "//", ".kt": "//", ".scala": "//", ".php": "//", ".dart": "//", ".css": "//", ".scss": "//",
	".py": "#", ".sh": "#", ".bash": "#", ".zsh": "#", ".rb": "#", ".pl": "#", ".yaml": "#", ".yml": "#",
	".toml": "#", ".conf": "#", ".cfg": "#", ".mk": "#", ".r": "#", ".ps1": "#", ".tf": "#", ".nim": "#",
	".sql": "--", ".lua": "--", ".hs": "--", ".ada": "--", ".vim": "\"", ".bat": "REM", ".cmd": "REM",
	".asm": ";", ".ini": ";", ".lisp": ";;", ".el": ";;", ".clj": ";;", ".scm": ";;", ".tex": "%",
	".erl": "%", ".m": "%", ".bas": "'", ".vb": "'", ".f90": "!",
}

func commentPrefix(filename string) string {
	base := filepath.Base(filename)
	switch strings.ToLower(base) {
	case "makefile", "gnumakefile", "dockerfile", ".gitignore", ".bashrc", ".profile", ".zshrc":
		return "#"
	}
	if p, ok := commentPrefixes[strings.ToLower(filepath.Ext(base))]; ok {
		return p
	}
	return "#"
}

func cmdToggleComment(e *Editor) {
	b := e.Buf()
	from, to := e.blockLines()
	prefix := commentPrefix(b.Filename)
	allCommented := true
	minIndent := -1
	for i := from; i <= to; i++ {
		line := string(b.Line(i))
		t := strings.TrimLeft(line, " \t")
		if t == "" {
			continue
		}
		if !strings.HasPrefix(t, prefix) {
			allCommented = false
		}
		if ind := len([]rune(line)) - len([]rune(t)); minIndent < 0 || ind < minIndent {
			minIndent = ind
		}
	}
	if minIndent < 0 {
		return
	}
	c := e.Cursor()
	delta := 0
	e.edit("", func() {
		for i := from; i <= to; i++ {
			line := b.Line(i)
			t := strings.TrimLeft(string(line), " \t")
			if t == "" {
				continue
			}
			ind := len(line) - len([]rune(t))
			if allCommented {
				n := len([]rune(prefix))
				if strings.HasPrefix(t[len(prefix):], " ") {
					n++
				}
				b.Delete(Pos{i, ind}, Pos{i, ind + n})
				if i == c.Line {
					delta = -n
				}
			} else {
				b.Insert(Pos{i, minIndent}, prefix+" ")
				if i == c.Line {
					delta = len([]rune(prefix)) + 1
				}
			}
		}
	})
	e.setCursor(Pos{c.Line, max(0, c.Col+delta)})
	if allCommented {
		e.Message("Uncommented %s", plural(to-from+1, "line"))
	} else {
		e.Message("Commented %s", plural(to-from+1, "line"))
	}
}

func plural(n int, w string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", w)
	}
	return fmt.Sprintf("%d %ss", n, w)
}

// ---------------------------------------------------------------- keymaps

// userBind is a binding made by a script; it is replayed after a keymap
// switch so scripts don't need to be re-run.
type userBind struct {
	spec string
	b    *Binding // nil means unbind
}

// UserBind binds a key on behalf of a script.
func (e *Editor) UserBind(spec string, b Binding) {
	e.userBinds = append(e.userBinds, userBind{spec, &b})
	e.Bind(spec, b)
}

func (e *Editor) UserUnbind(spec string) {
	e.userBinds = append(e.userBinds, userBind{spec, nil})
	e.Unbind(spec)
}

// SetKeymap switches between the "qedit" and "vscode" key layouts.
func (e *Editor) SetKeymap(name string) error {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "vs" || name == "code" {
		name = KeymapVSCode
	}
	if name != KeymapQEdit && name != KeymapVSCode {
		return fmt.Errorf("unknown keymap %q (qedit or vscode)", name)
	}
	e.Opt.Keymap = name
	e.keymap = map[string]Binding{}
	e.prefixes = map[string]bool{}
	if name == KeymapVSCode {
		e.vscodeKeys()
	} else {
		e.defaultKeys()
	}
	e.commonKeys()
	for _, u := range e.userBinds {
		if u.b == nil {
			e.Unbind(u.spec)
		} else {
			e.Bind(u.spec, *u.b)
		}
	}
	e.selActive = false
	return nil
}

// commonKeys are shared by both layouts.
func (e *Editor) commonKeys() {
	m := map[string]string{
		"Shift-Left": "SelectLeft", "Shift-Right": "SelectRight", "Shift-Up": "SelectUp", "Shift-Down": "SelectDown",
		"Shift-Home": "SelectHome", "Shift-End": "SelectEnd", "Shift-PgUp": "SelectPageUp", "Shift-PgDn": "SelectPageDown",
		"Ctrl-Shift-Left": "SelectWordLeft", "Ctrl-Shift-Right": "SelectWordRight",
		"Ctrl-Shift-Home": "SelectBegFile", "Ctrl-Shift-End": "SelectEndFile",
		"Ctrl-_": "ToggleComment", "Alt-Up": "MoveLineUp", "Alt-Down": "MoveLineDown",
		"Alt-Shift-Up": "CopyLineUp", "Alt-Shift-Down": "CopyLineDown",
		// Alt-Y is free in both layouts. Ctrl+Tab combinations are avoided:
		// ChromeOS and many terminals use them to switch tabs.
		"Alt-Y": "ScriptWorkspace",
	}
	for k, c := range m {
		e.Bind(k, Binding{Cmd: c})
	}
}

// vscodeKeys installs a Visual Studio Code style layout. Keys VS Code uses
// that terminals cannot send (Ctrl+Shift+letter, Ctrl+Tab, ...) are omitted.
func (e *Editor) vscodeKeys() {
	m := map[string]string{
		"Up": "CursorUp", "Down": "CursorDown", "Left": "CharLeft", "Right": "CharRight",
		"Home": "HomeKey", "End": "EndLine", "PgUp": "PageUp", "PgDn": "PageDown",
		"Ctrl-Home": "BegFile", "Ctrl-End": "EndFile", "Ctrl-Left": "WordLeft", "Ctrl-Right": "WordRight",
		"Ctrl-Up": "ScrollUp", "Ctrl-Down": "ScrollDown",

		"Enter": "CReturn", "Backspace": "Backspace", "Del": "DelChar", "Tab": "IndentOrTab",
		"Shift-Tab": "Outdent", "Ins": "ToggleInsert", "Ctrl-Del": "DelRtWord", "Alt-Backspace": "DelLtWord",
		"Ctrl-Enter": "AddLine", "Ctrl-]": "ShiftRightTab",

		"Ctrl-C": "Copy", "Ctrl-X": "Cut", "Ctrl-V": "Paste",
		"Ctrl-Ins": "Copy", "Shift-Del": "Cut", "Shift-Ins": "Paste",
		"Ctrl-Z": "Undo", "Ctrl-Y": "Redo",
		"Ctrl-A": "SelectAll", "Ctrl-L": "SelectLine", "Ctrl-D": "SelectWordNext",

		// Terminals send Ctrl-H as Backspace, so Replace is on Ctrl-R.
		"Ctrl-F": "QuickFind", "Ctrl-R": "QuickReplace", "F3": "RepeatFind", "Shift-F3": "RepeatFindBack",
		"Ctrl-G": "GotoLine",

		"Ctrl-S": "SaveFile", "Ctrl-O": "EditFile", "Ctrl-P": "QuickOpen", "Ctrl-E": "QuickOpen",
		"Ctrl-B": "QuickOpen", "Ctrl-N": "NewFile", "Ctrl-W": "QuitFile", "Ctrl-Q": "Exit",
		"Ctrl-K R": "ListFiles", "Ctrl-PgUp": "PrevFile", "Ctrl-PgDn": "NextFile",
		"Ctrl-K S": "SaveAllFiles", "Ctrl-K W": "QuitFile", "Ctrl-K Z": "ZoomWindow",

		"Ctrl-\\": "HorizontalWindow", "F6": "NextWindow", "Shift-F6": "PrevWindow",

		"F1": "ListCommands", "Ctrl-K H": "Help", "Escape": "EscClear",
		"F10": "MainMenu", "F12": "ToggleLineNumbers", "Ctrl-Space": "Shell", "F9": "Shell",
		"Ctrl-K M": "MacroRecord", "Ctrl-K P": "MacroPlay", "Ctrl-K J": "EvalJS",
		"Ctrl-K U": "UpperCase", "Ctrl-K L": "LowerCase", "Ctrl-K C": "ToggleComment",
		"Ctrl-K ,": "Settings",
	}
	for k, c := range m {
		e.Bind(k, Binding{Cmd: c})
	}
	e.prefixes["Ctrl-K"] = true
	// Alt+letter opens the menu with that hotkey, as in VS Code.
	for _, mn := range e.menus {
		if hk, t := hotkey(mn.Title); hk != 0 {
			e.Bind("Alt-"+string(hk), Binding{Cmd: "Menu" + t})
		}
	}
}

// registerMenuCommands adds a "Menu<Title>" command for each menu.
func (e *Editor) registerMenuCommands() {
	for i, mn := range e.menus {
		idx := i
		_, t := hotkey(mn.Title)
		e.addCmd("Menu"+t, "Open the "+t+" menu", func(e *Editor) { e.MenuLoop(idx) })
	}
}
