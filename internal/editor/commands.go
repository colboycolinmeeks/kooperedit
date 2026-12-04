// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package editor

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

type Command struct {
	Name string
	Desc string
	Fn   func(e *Editor)
}

func (e *Editor) addCmd(name, desc string, fn func(e *Editor)) {
	e.commands[strings.ToLower(name)] = &Command{name, desc, fn}
}

// CommandNames returns all command names, sorted.
func (e *Editor) CommandNames() []string {
	var out []string
	for _, c := range e.commands {
		out = append(out, c.Name)
	}
	sort.Strings(out)
	return out
}

func (e *Editor) registerCommands() {
	// ---------------------------------------------------- cursor movement
	e.addCmd("CursorUp", "Cursor up one line", func(e *Editor) { e.moveVertical(e.Cursor().Line - 1) })
	e.addCmd("CursorDown", "Cursor down one line", func(e *Editor) { e.moveVertical(e.Cursor().Line + 1) })
	e.addCmd("CursorLeft", "Cursor left", func(e *Editor) {
		c := e.Cursor()
		if c.Col > 0 {
			e.setCursor(Pos{c.Line, c.Col - 1})
		}
	})
	e.addCmd("CursorRight", "Cursor right", func(e *Editor) {
		c := e.Cursor()
		if c.Col < 4096 {
			e.setCursor(Pos{c.Line, c.Col + 1})
		}
	})
	e.addCmd("WordLeft", "Cursor to previous word", cmdWordLeft)
	e.addCmd("WordRight", "Cursor to next word", cmdWordRight)
	e.addCmd("BegLine", "Cursor to beginning of line", func(e *Editor) { e.setCursor(Pos{e.Cursor().Line, 0}) })
	e.addCmd("EndLine", "Cursor to end of line", func(e *Editor) { e.setCursor(Pos{e.Cursor().Line, len(e.line())}) })
	e.addCmd("HomeKey", "Toggle between first non-blank and column 1", func(e *Editor) {
		c := e.Cursor()
		ind := len(leadingWS(e.line()))
		if c.Col == ind {
			ind = 0
		}
		e.setCursor(Pos{c.Line, ind})
	})
	e.addCmd("BegFile", "Cursor to beginning of file", func(e *Editor) { e.savePos(); e.setCursor(Pos{0, 0}) })
	e.addCmd("EndFile", "Cursor to end of file", func(e *Editor) {
		e.savePos()
		n := e.Buf().LineCount() - 1
		e.setCursor(Pos{n, len(e.Buf().Line(n))})
	})
	e.addCmd("TopOfScreen", "Cursor to top of window", func(e *Editor) { e.moveVertical(e.Win().Top) })
	e.addCmd("BottomOfScreen", "Cursor to bottom of window", func(e *Editor) {
		w := e.Win()
		e.moveVertical(w.Top + w.textRows() - 1)
	})
	e.addCmd("PageUp", "Page up", func(e *Editor) {
		w := e.Win()
		n := w.textRows() - 1
		if n < 1 {
			n = 1
		}
		w.Top = max(0, w.Top-n)
		e.moveVertical(w.Cursor.Line - n)
	})
	e.addCmd("PageDown", "Page down", func(e *Editor) {
		w := e.Win()
		n := w.textRows() - 1
		if n < 1 {
			n = 1
		}
		if w.Top+n < w.Buf.LineCount() {
			w.Top += n
		}
		e.moveVertical(w.Cursor.Line + n)
	})
	e.addCmd("ScrollUp", "Scroll text down one line", func(e *Editor) {
		w := e.Win()
		if w.Top > 0 {
			w.Top--
			if w.Cursor.Line >= w.Top+w.textRows() {
				e.moveVertical(w.Cursor.Line - 1)
			}
		}
	})
	e.addCmd("ScrollDown", "Scroll text up one line", func(e *Editor) {
		w := e.Win()
		if w.Top < w.Buf.LineCount()-1 {
			w.Top++
			if w.Cursor.Line < w.Top {
				e.moveVertical(w.Top)
			}
		}
	})
	e.addCmd("ScrollLeft", "Scroll view left", func(e *Editor) {
		w := e.Win()
		if w.Left > 0 {
			w.Left--
		}
	})
	e.addCmd("ScrollRight", "Scroll view right", func(e *Editor) { e.Win().Left++ })
	e.addCmd("MakeCtrOfScreen", "Center cursor line in window", func(e *Editor) {
		w := e.Win()
		w.Top = max(0, w.Cursor.Line-w.textRows()/2)
	})
	e.addCmd("MakeTopOfScreen", "Make cursor line top of window", func(e *Editor) { e.Win().Top = e.Cursor().Line })
	e.addCmd("MakeBotOfScreen", "Make cursor line bottom of window", func(e *Editor) {
		w := e.Win()
		w.Top = max(0, w.Cursor.Line-w.textRows()+1)
	})
	e.addCmd("GotoLine", "Go to line number", func(e *Editor) {
		s, ok := e.Prompt("Go to line:", "", "line")
		if !ok || s == "" {
			return
		}
		n, err := strconv.Atoi(strings.TrimSpace(s))
		if err != nil {
			e.Error("Invalid line number")
			return
		}
		e.savePos()
		e.setCursor(Pos{n - 1, 0})
		e.Exec("MakeCtrOfScreen")
	})
	e.addCmd("GotoColumn", "Go to column", func(e *Editor) {
		s, ok := e.Prompt("Go to column:", "", "col")
		if !ok || s == "" {
			return
		}
		n, err := strconv.Atoi(strings.TrimSpace(s))
		if err != nil || n < 1 {
			e.Error("Invalid column")
			return
		}
		e.setCursor(Pos{e.Cursor().Line, e.idxForVis(e.line(), n-1)})
	})
	e.addCmd("PrevPosition", "Return to previous position", func(e *Editor) {
		w := e.Win()
		p := w.savedPos
		w.savedPos = w.Cursor
		e.setCursor(p)
	})
	e.addCmd("Tab", "Tab right (inserts spaces in insert mode)", func(e *Editor) {
		c := e.Cursor()
		vis := e.cursorVis()
		next := (vis/e.tabw() + 1) * e.tabw()
		if !e.Opt.Insert {
			e.setCursor(Pos{c.Line, e.idxForVis(e.line(), next)})
			return
		}
		e.edit("", func() {
			txt := "\t"
			if e.Opt.ExpandTabs {
				txt = strings.Repeat(" ", next-vis)
			}
			e.Win().Cursor = e.Buf().Insert(c, txt)
		})
	})
	e.addCmd("TabLeft", "Tab left", func(e *Editor) {
		vis := e.cursorVis()
		prev := max(0, ((vis-1)/e.tabw())*e.tabw())
		e.setCursor(Pos{e.Cursor().Line, e.idxForVis(e.line(), prev)})
	})
	e.addCmd("MatchPairs", "Find matching bracket", cmdMatchPairs)

	// placemarks Ctrl-K 0..9 / Ctrl-Q 0..9
	for i := 0; i <= 9; i++ {
		n := i
		e.addCmd(fmt.Sprintf("SetMark%d", n), "Set placemark", func(e *Editor) {
			e.marks[n] = markPos{e.Buf(), e.Cursor()}
			e.Message("Placemark %d set", n)
		})
		e.addCmd(fmt.Sprintf("GotoMark%d", n), "Go to placemark", func(e *Editor) {
			m, ok := e.marks[n]
			if !ok || e.bufIndex(m.buf) < 0 {
				e.Error("Placemark %d not set", n)
				return
			}
			e.savePos()
			e.rememberPos()
			e.showBuffer(m.buf)
			e.setCursor(m.pos)
		})
	}

	// ---------------------------------------------------- editing
	e.addCmd("CReturn", "Enter: split line (insert) or next line", cmdCReturn)
	e.addCmd("Backspace", "Delete character left of cursor", cmdBackspace)
	e.addCmd("DelChar", "Delete character at cursor", cmdDelChar)
	e.addCmd("DelLine", "Delete cursor line", func(e *Editor) {
		c := e.Cursor()
		e.edit("", func() {
			txt := e.Buf().DeleteLines(c.Line, c.Line)
			e.pushKill(txt, true)
			if e.Buf().LineCount() == 0 {
				e.Buf().Lines = [][]rune{{}}
			}
		})
		e.setCursor(Pos{min(c.Line, e.Buf().LineCount()-1), c.Col})
	})
	e.addCmd("DelToEol", "Delete to end of line", func(e *Editor) {
		c := e.Cursor()
		e.edit("", func() {
			e.pushKill(e.Buf().Delete(c, Pos{c.Line, len(e.line())}), false)
		})
	})
	e.addCmd("DelBegLine", "Delete to beginning of line", func(e *Editor) {
		c := e.Cursor()
		e.edit("", func() {
			e.pushKill(e.Buf().Delete(Pos{c.Line, 0}, Pos{c.Line, min(c.Col, len(e.line()))}), false)
		})
		e.setCursor(Pos{c.Line, 0})
	})
	e.addCmd("DelRtWord", "Delete word right", func(e *Editor) {
		c := e.Cursor()
		line := e.line()
		if c.Col >= len(line) {
			e.Exec("DelChar")
			return
		}
		end := c.Col
		if isWordChar(line[end]) {
			for end < len(line) && isWordChar(line[end]) {
				end++
			}
		} else if line[end] != ' ' && line[end] != '\t' {
			end++
		}
		for end < len(line) && (line[end] == ' ' || line[end] == '\t') {
			end++
		}
		e.edit("", func() { e.pushKill(e.Buf().Delete(c, Pos{c.Line, end}), false) })
	})
	e.addCmd("DelLtWord", "Delete word left", func(e *Editor) {
		c := e.Cursor()
		if c.Col == 0 {
			e.Exec("Backspace")
			return
		}
		if c.Col > len(e.line()) {
			e.setCursor(Pos{c.Line, len(e.line())})
			return
		}
		cmdWordLeft(e)
		p := e.Cursor()
		if p.Line != c.Line {
			p = Pos{c.Line, 0}
		}
		e.edit("", func() { e.pushKill(e.Buf().Delete(p, c), false) })
		e.setCursor(p)
	})
	e.addCmd("AddLine", "Add a blank line after cursor line", func(e *Editor) {
		c := e.Cursor()
		e.edit("", func() {
			e.Buf().Insert(Pos{c.Line, len(e.line())}, "\n")
		})
		e.moveVertical(c.Line + 1)
	})
	e.addCmd("InsertLine", "Insert a blank line above cursor line", func(e *Editor) {
		c := e.Cursor()
		e.edit("", func() { e.Buf().Insert(Pos{c.Line, 0}, "\n") })
		e.setCursor(c)
	})
	e.addCmd("SplitLine", "Split line at cursor (cursor stays)", func(e *Editor) {
		c := e.Cursor()
		if c.Col > len(e.line()) {
			c.Col = len(e.line())
		}
		e.edit("", func() { e.Buf().Insert(c, "\n") })
		e.Win().Cursor = e.Cursor()
	})
	e.addCmd("JoinLine", "Join next line to end of cursor line", func(e *Editor) {
		c := e.Cursor()
		if c.Line >= e.Buf().LineCount()-1 {
			return
		}
		e.edit("", func() {
			l := len(e.line())
			at := Pos{c.Line, max(l, c.Col)}
			if c.Col > l {
				e.Buf().Insert(Pos{c.Line, l}, strings.Repeat(" ", c.Col-l))
			}
			e.Buf().Delete(at, Pos{c.Line + 1, 0})
		})
	})
	e.addCmd("DupLine", "Duplicate cursor line", func(e *Editor) {
		c := e.Cursor()
		e.edit("", func() { e.Buf().Insert(Pos{c.Line, len(e.line())}, "\n"+string(e.line())) })
		e.Win().Cursor = Pos{c.Line + 1, c.Col}
	})
	e.addCmd("UnKill", "Undelete last deleted text", func(e *Editor) {
		if len(e.kill) == 0 {
			e.Error("Nothing to undelete")
			return
		}
		k := e.kill[len(e.kill)-1]
		e.kill = e.kill[:len(e.kill)-1]
		c := e.Cursor()
		e.edit("", func() {
			if k.lines {
				e.Buf().Insert(Pos{c.Line, 0}, k.text)
			} else {
				e.Buf().Insert(c, k.text)
			}
		})
		e.setCursor(c)
	})
	e.addCmd("RestoreLine", "Restore cursor line to its original state", func(e *Editor) {
		c := e.Cursor()
		if e.restoreLineBuf != e.Buf() || e.restoreLine != c.Line {
			return
		}
		e.edit("", func() { e.Buf().ReplaceLine(c.Line, e.restoreText) })
		e.setCursor(c)
	})
	e.addCmd("Undo", "Undo last change", func(e *Editor) {
		p, ok := e.Buf().Undo()
		if !ok {
			e.Error("Nothing to undo")
			return
		}
		e.setCursor(p)
		e.fixupAfterEdit()
	})
	e.addCmd("Redo", "Redo last undone change", func(e *Editor) {
		p, ok := e.Buf().Redo()
		if !ok {
			e.Error("Nothing to redo")
			return
		}
		e.setCursor(p)
		e.fixupAfterEdit()
	})
	e.addCmd("Literal", "Insert next key literally", func(e *Editor) {
		e.literalNext = true
		e.Message("Literal: press key to insert")
	})
	e.addCmd("ToggleInsert", "Toggle insert/overwrite mode", func(e *Editor) { e.Opt.Insert = !e.Opt.Insert })
	e.addCmd("ToggleIndent", "Toggle auto indent", func(e *Editor) { e.Opt.AutoIndent = !e.Opt.AutoIndent })
	e.addCmd("ToggleLineNumbers", "Show/hide line numbers", func(e *Editor) {
		e.Opt.LineNumbers = !e.Opt.LineNumbers
		e.Win().Left = 0
		e.Message("Line numbers %s", map[bool]string{true: "on", false: "off"}[e.Opt.LineNumbers])
	})
	e.addCmd("ToggleMouse", "Turn mouse support on/off", func(e *Editor) {
		e.Opt.Mouse = !e.Opt.Mouse
		e.applyMouse()
		e.Message("Mouse %s", map[bool]string{true: "on", false: "off (terminal selection works normally)"}[e.Opt.Mouse])
	})
	e.addCmd("ToggleKeymap", "Switch between QEdit and VS Code keys", func(e *Editor) {
		if e.vscode() {
			e.Exec("UseQEditKeys")
		} else {
			e.Exec("UseVSCodeKeys")
		}
	})
	e.addCmd("ToggleWordWrap", "Toggle word wrap", func(e *Editor) { e.Opt.WordWrap = !e.Opt.WordWrap })
	e.addCmd("ToggleTabsExpand", "Toggle expanding tabs to spaces", func(e *Editor) {
		e.Opt.ExpandTabs = !e.Opt.ExpandTabs
		e.Message("Expand tabs: %v", e.Opt.ExpandTabs)
	})
	e.addCmd("SetRightMargin", "Set right margin", func(e *Editor) {
		if n, ok := e.promptInt("Right margin:", e.Opt.RightMargin); ok && n > 0 {
			e.Opt.RightMargin = n
		}
	})
	e.addCmd("SetLeftMargin", "Set left margin", func(e *Editor) {
		if n, ok := e.promptInt("Left margin:", e.Opt.LeftMargin); ok && n >= 0 {
			e.Opt.LeftMargin = n
		}
	})
	e.addCmd("SetTabWidth", "Set tab width", func(e *Editor) {
		if n, ok := e.promptInt("Tab width:", e.Opt.TabWidth); ok && n > 0 && n <= 32 {
			e.Opt.TabWidth = n
		}
	})
	e.addCmd("WrapPara", "Reformat paragraph to margins", cmdWrapPara)
	e.addCmd("CenterLine", "Center line between margins", func(e *Editor) {
		c := e.Cursor()
		t := strings.TrimSpace(string(e.line()))
		width := e.Opt.RightMargin - e.Opt.LeftMargin
		pad := e.Opt.LeftMargin + max(0, (width-len([]rune(t)))/2)
		e.edit("", func() { e.Buf().ReplaceLine(c.Line, strings.Repeat(" ", pad)+t) })
	})
	e.addCmd("UpperCase", "Upper case block or word", func(e *Editor) { e.caseOp(unicode.ToUpper) })
	e.addCmd("LowerCase", "Lower case block or word", func(e *Editor) { e.caseOp(unicode.ToLower) })
	e.addCmd("FlipCase", "Flip case of block or word", func(e *Editor) {
		e.caseOp(func(r rune) rune {
			if unicode.IsUpper(r) {
				return unicode.ToLower(r)
			}
			return unicode.ToUpper(r)
		})
	})
	e.addCmd("AsciiChart", "Show ASCII chart and insert a character", cmdAsciiChart)
	e.addCmd("InsertDate", "Insert the date", func(e *Editor) { e.InsertText(time.Now().Format("2006-01-02")) })
	e.addCmd("InsertTime", "Insert the time", func(e *Editor) { e.InsertText(time.Now().Format("15:04:05")) })

	// ---------------------------------------------------- blocks
	e.registerBlockCommands()

	// ---------------------------------------------------- search
	e.addCmd("Find", "Find text", cmdFind)
	e.addCmd("FindReplace", "Find and replace", cmdReplace)
	e.addCmd("RepeatFind", "Repeat last find/replace", cmdRepeatFind)
	e.addCmd("IncrementalSearch", "Incremental search", cmdISearch)

	// ---------------------------------------------------- files
	e.addCmd("EditFile", "Load a file for editing", cmdEditFile)
	e.addCmd("NextFile", "Switch to next file", func(e *Editor) { e.cycleFile(1) })
	e.addCmd("PrevFile", "Switch to previous file", func(e *Editor) { e.cycleFile(-1) })
	e.addCmd("ListFiles", "Pick from the list of loaded files", func(e *Editor) {
		var items []string
		cur := 0
		for i, b := range e.Buffers {
			m := " "
			if b.Modified {
				m = "*"
			}
			items = append(items, m+" "+b.Filename)
			if b == e.Buf() {
				cur = i
			}
		}
		if i := e.Pick("Loaded Files", items, cur); i >= 0 {
			e.rememberPos()
			e.showBuffer(e.Buffers[i])
		}
	})
	e.addCmd("NewFile", "Create a new unnamed file", func(e *Editor) {
		e.rememberPos()
		b := NewBuffer("")
		e.Buffers = append(e.Buffers, b)
		e.showBuffer(b)
	})
	e.addCmd("SaveFile", "Save current file", func(e *Editor) { e.saveBuffer(e.Buf(), false) })
	e.addCmd("SaveAs", "Save file under a new name", func(e *Editor) { e.saveBuffer(e.Buf(), true) })
	e.addCmd("SaveAllFiles", "Save all modified files", func(e *Editor) {
		for _, b := range e.Buffers {
			if b.Modified && !e.saveBuffer(b, false) {
				return
			}
		}
		e.Message("All files saved")
	})
	e.addCmd("ChangeFilename", "Change the name of the current file", func(e *Editor) {
		s, ok := e.Prompt("New filename:", e.Buf().Filename, "file")
		if !ok || s == "" {
			return
		}
		abs, _ := filepath.Abs(expandHome(s))
		e.Buf().Filename = abs
		e.Buf().Modified = true
	})
	e.addCmd("SaveAndQuitFile", "Save file and remove it from the editor", func(e *Editor) {
		if e.saveBuffer(e.Buf(), false) {
			e.dropCurrent()
		}
	})
	e.addCmd("QuitFile", "Quit current file (asks to save if modified)", func(e *Editor) {
		b := e.Buf()
		if b.Modified {
			switch e.YesNo("Save changes") {
			case 'Y':
				if !e.saveBuffer(b, false) {
					return
				}
			case 'N':
			default:
				return
			}
		}
		e.dropCurrent()
	})
	e.addCmd("Exit", "Exit editor (asks to save modified files)", func(e *Editor) {
		for _, b := range append([]*Buffer{}, e.Buffers...) {
			if !b.Modified {
				continue
			}
			e.rememberPos()
			e.showBuffer(b)
			e.ensureVisible()
			switch e.YesNo("Save changes to " + filepath.Base(b.Filename)) {
			case 'Y':
				if !e.saveBuffer(b, false) {
					return
				}
			case 'N':
			default:
				return
			}
		}
		e.quit = true
	})
	e.addCmd("SaveAllAndExit", "Save all modified files and exit", func(e *Editor) {
		for _, b := range e.Buffers {
			if b.Modified && !e.saveBuffer(b, false) {
				return
			}
		}
		e.quit = true
	})
	e.addCmd("InsertFile", "Insert a file at the cursor", cmdReadBlock)

	// ---------------------------------------------------- windows
	e.addCmd("HorizontalWindow", "Split window horizontally", func(e *Editor) {
		if e.ws.active {
			e.Error("Close the script workspace before splitting windows")
			return
		}
		if len(e.Windows) >= 8 {
			e.Error("Too many windows")
			return
		}
		w := e.Win()
		if w.H < 4 {
			e.Error("Window too small to split")
			return
		}
		w.zoomed = false
		nw := &Window{Buf: w.Buf, Cursor: w.Cursor, Top: w.Top, desiredVis: -1}
		e.Windows = append(e.Windows[:e.win+1], append([]*Window{nw}, e.Windows[e.win+1:]...)...)
		e.win++
		e.layout()
		// After a split both windows should show the file; QEdit lets you
		// then load a different file into the new window.
	})
	e.addCmd("NextWindow", "Go to next window", func(e *Editor) { e.switchWindow(1) })
	e.addCmd("PrevWindow", "Go to previous window", func(e *Editor) { e.switchWindow(-1) })
	e.addCmd("ZoomWindow", "Zoom (toggle full screen) current window", func(e *Editor) {
		w := e.Win()
		z := !w.zoomed
		for _, o := range e.Windows {
			o.zoomed = false
		}
		w.zoomed = z
		e.layout()
	})
	e.addCmd("CloseWindow", "Close current window", func(e *Editor) {
		if e.ws.active {
			e.exitWorkspace()
			return
		}
		if len(e.Windows) == 1 {
			e.Error("Can't close the only window")
			return
		}
		e.Windows = append(e.Windows[:e.win], e.Windows[e.win+1:]...)
		if e.win >= len(e.Windows) {
			e.win = len(e.Windows) - 1
		}
		e.layout()
	})
	e.addCmd("OneWindow", "Close all other windows", func(e *Editor) {
		if e.ws.active {
			e.exitWorkspace()
		}
		w := e.Win()
		w.zoomed = false
		e.Windows = []*Window{w}
		e.win = 0
		e.layout()
	})
	e.addCmd("GrowWindow", "Make current window bigger", func(e *Editor) { e.resizeWindow(1) })
	e.addCmd("ShrinkWindow", "Make current window smaller", func(e *Editor) { e.resizeWindow(-1) })

	// ---------------------------------------------------- misc
	e.addCmd("MainMenu", "Pull down menus", func(e *Editor) { e.MenuLoop(0) })
	e.addCmd("Help", "Show help", cmdHelp)
	e.addCmd("WhatsNew", "Show what's new in this version", cmdWhatsNew)
	e.addCmd("About", "Show the version and build information", cmdAbout)
	e.addCmd("ListCommands", "List all commands and run one", func(e *Editor) {
		names := e.CommandNames()
		items := make([]string, len(names))
		for i, n := range names {
			k := e.keyFor(n)
			items[i] = fmt.Sprintf("%-20s %-10s %s", n, k, e.commands[strings.ToLower(n)].Desc)
		}
		if i := e.Pick("Commands", items, 0); i >= 0 {
			e.Exec(names[i])
		}
	})
	e.addCmd("ExecCommand", "Run a command by name", func(e *Editor) {
		s, ok := e.Prompt("Command:", "", "cmd")
		if ok && s != "" {
			e.Exec(strings.TrimSpace(s))
		}
	})
	e.addCmd("Shell", "Shell to the operating system", func(e *Editor) { e.runShell("") })
	e.addCmd("DosCommand", "Execute an OS command", func(e *Editor) {
		s, ok := e.Prompt("Execute:", "", "dos")
		if ok && s != "" {
			e.runShell(s)
		}
	})
	e.addCmd("ShowEntryScreen", "Show the screen as it was when the editor started", func(e *Editor) {
		if e.screen == nil {
			return
		}
		e.screen.Suspend()
		fmt.Print("\r\n(Press Enter to return to the editor)")
		var b [1]byte
		os.Stdin.Read(b[:])
		e.screen.Resume()
	})
	e.addCmd("Settings", "Change editor settings", cmdSettings)
	e.addCmd("PrintFile", "Print the file", func(e *Editor) { e.printText(e.Buf().Text()) })
	e.addCmd("PrintBlock", "Print the marked block", func(e *Editor) {
		t, _, ok := e.blockText()
		if !ok {
			e.Error("No block")
			return
		}
		e.printText(t)
	})
	e.addCmd("PrintSetup", "Set the print command", func(e *Editor) {
		s, ok := e.Prompt("Print command (text is piped to it):", e.Opt.PrintDevice, "print")
		if ok && s != "" {
			e.Opt.PrintDevice = s
		}
	})
	e.addCmd("FormFeed", "Insert a form feed", func(e *Editor) { e.InsertText("\f") })

	// ---------------------------------------------------- macros & scripting
	e.addCmd("MacroRecord", "Start/stop keyboard macro recording", cmdMacroRecord)
	e.addCmd("MacroPlay", "Play the scrap macro", func(e *Editor) {
		m, ok := e.macros["scrap"]
		if !ok {
			e.Error("No scrap macro recorded")
			return
		}
		e.playMacro(m)
	})
	e.addCmd("MacroRepeat", "Play the scrap macro N times", func(e *Editor) {
		m, ok := e.macros["scrap"]
		if !ok {
			e.Error("No scrap macro recorded")
			return
		}
		if n, ok := e.promptInt("Repeat count:", 1); ok {
			for i := 0; i < n; i++ {
				e.playMacro(m)
			}
		}
	})
	e.addCmd("SaveMacros", "Save keyboard macros to a file", cmdSaveMacros)
	e.addCmd("LoadMacros", "Load keyboard macros from a file", cmdLoadMacros)
	e.addCmd("ListMacros", "List keyboard macros", func(e *Editor) {
		var lines []string
		for k, m := range e.macros {
			lines = append(lines, fmt.Sprintf("{%-12s} %d keys", k, len(m)))
		}
		sort.Strings(lines)
		if len(lines) == 0 {
			lines = []string{"No macros defined. Use MacroRecord to record one."}
		}
		e.ShowText("Keyboard Macros", lines)
	})
	e.addCmd("RunScript", "Run a JavaScript file", func(e *Editor) {
		s, ok := e.Prompt("JavaScript file to run:", "", "script")
		if !ok || s == "" {
			return
		}
		if err := e.script.RunFile(expandHome(s)); err != nil {
			e.Error("%v", err)
		}
	})
	e.addCmd("EvalJS", "Evaluate a JavaScript expression", func(e *Editor) {
		s, ok := e.Prompt("JavaScript:", "", "js")
		if !ok || s == "" {
			return
		}
		v, err := e.script.Eval(s)
		if err != nil {
			e.Error("%v", err)
		} else if v != "" && v != "undefined" {
			e.Message("= %s", v)
		}
	})
	e.addCmd("ReloadScripts", "Reload init.js and scripts directory", func(e *Editor) {
		if err := e.script.LoadStartup(); err != nil {
			e.Error("%v", err)
		} else {
			e.Message("Scripts reloaded")
		}
	})
	e.addCmd("EditInitScript", "Open init.js for editing", func(e *Editor) {
		p := ConfigPath("init.js")
		os.MkdirAll(filepath.Dir(p), 0o755)
		if _, err := os.Stat(p); os.IsNotExist(err) {
			os.WriteFile(p, []byte(sampleInit), 0o644)
		}
		e.rememberPos()
		if err := e.OpenFile(p); err != nil {
			e.Error("%v", err)
		}
	})
}

// ---------------------------------------------------- helpers

func (e *Editor) savePos() { e.Win().savedPos = e.Cursor() }

func (e *Editor) promptInt(title string, def int) (int, bool) {
	s, ok := e.Prompt(title, strconv.Itoa(def), "num")
	if !ok {
		return 0, false
	}
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		e.Error("Invalid number")
		return 0, false
	}
	return n, true
}

// InsertText inserts text at the cursor and moves past it.
func (e *Editor) InsertText(s string) {
	e.edit("", func() { e.Win().Cursor = e.Buf().Insert(e.Cursor(), s) })
	e.Win().desiredVis = -1
}

func (e *Editor) cycleFile(d int) {
	if len(e.Buffers) < 2 {
		e.Message("Only one file loaded")
		return
	}
	e.rememberPos()
	i := e.bufIndex(e.Buf())
	e.showBuffer(e.Buffers[(i+d+len(e.Buffers))%len(e.Buffers)])
}

func (e *Editor) switchWindow(d int) {
	if len(e.Windows) < 2 {
		return
	}
	zoom := e.Win().zoomed
	e.Win().zoomed = false
	e.win = (e.win + d + len(e.Windows)) % len(e.Windows)
	e.Win().zoomed = zoom
	e.layout()
}

func (e *Editor) resizeWindow(d int) {
	if len(e.Windows) < 2 {
		return
	}
	w := e.Win()
	other := e.win + 1
	if other >= len(e.Windows) {
		other = e.win - 1
	}
	o := e.Windows[other]
	if o.H-d < 2 || w.H+d < 2 {
		return
	}
	w.H += d
	o.H -= d
	// recompute Y positions
	y := 0
	for _, x := range e.Windows {
		x.Y = y
		y += x.H
	}
}

// dropCurrent removes the current buffer; exits if it was the last one.
func (e *Editor) dropCurrent() {
	if !e.closeBuffer(e.Buf()) {
		e.quit = true
	}
}

func (e *Editor) saveBuffer(b *Buffer, askName bool) bool {
	name := b.Filename
	if askName || name == "" {
		s, ok := e.Prompt("Save as:", name, "file")
		if !ok || s == "" {
			return false
		}
		abs, _ := filepath.Abs(expandHome(s))
		if abs != b.Filename {
			if _, err := os.Stat(abs); err == nil && e.YesNo("Overwrite existing "+filepath.Base(abs)) != 'Y' {
				return false
			}
		}
		name = abs
		b.Filename = abs
	}
	if e.Opt.Backups {
		if err := writeBackup(name); err != nil {
			e.Error("Backup of %s failed: %v", filepath.Base(name), err)
			return false
		}
	}
	if err := b.Save(name); err != nil {
		e.Error("Error saving %s: %v", name, err)
		return false
	}
	for _, h := range e.saveHooks {
		h(name)
	}
	e.Message("Saved %s", filepath.Base(name))
	return true
}

// writeBackup copies name to name.bak with the same permissions as name.
// The copy is written owner-only first, so a private file's backup is
// never readable by others, even briefly. A missing file needs no backup.
func writeBackup(name string) error {
	st, err := os.Stat(name)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	data, err := os.ReadFile(name)
	if err != nil {
		return err
	}
	bak := name + ".bak"
	f, err := os.OpenFile(bak, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if err := f.Chmod(0o600); err != nil { // an older .bak may be more open
		f.Close()
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Chmod(bak, st.Mode().Perm())
}

func (e *Editor) runShell(cmdline string) {
	if e.screen == nil {
		return
	}
	e.screen.Suspend()
	sh := os.Getenv("SHELL")
	if sh == "" {
		sh = "/bin/sh"
	}
	var c *exec.Cmd
	if cmdline == "" {
		fmt.Println("Type 'exit' to return to the editor.")
		c = exec.Command(sh)
	} else {
		c = exec.Command(sh, "-c", cmdline)
	}
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	c.Run()
	if cmdline != "" {
		fmt.Print("\r\nPress Enter to return to the editor...")
		var b [1]byte
		os.Stdin.Read(b[:])
	}
	e.screen.Resume()
}

func (e *Editor) printText(text string) {
	c := exec.Command("sh", "-c", e.Opt.PrintDevice)
	c.Stdin = strings.NewReader(text)
	if out, err := c.CombinedOutput(); err != nil {
		e.Error("Print failed: %v %s", err, strings.TrimSpace(string(out)))
		return
	}
	e.Message("Printed via: %s", e.Opt.PrintDevice)
}

func cmdWordLeft(e *Editor) {
	c := e.Cursor()
	line := e.line()
	col := min(c.Col, len(line))
	if col == 0 {
		if c.Line > 0 {
			e.setCursor(Pos{c.Line - 1, len(e.Buf().Line(c.Line - 1))})
		}
		return
	}
	for col > 0 && !isWordChar(line[col-1]) {
		col--
	}
	for col > 0 && isWordChar(line[col-1]) {
		col--
	}
	e.setCursor(Pos{c.Line, col})
}

func cmdWordRight(e *Editor) {
	c := e.Cursor()
	line := e.line()
	col := c.Col
	if col >= len(line) {
		if c.Line < e.Buf().LineCount()-1 {
			next := e.Buf().Line(c.Line + 1)
			e.setCursor(Pos{c.Line + 1, len(leadingWS(next))})
		}
		return
	}
	for col < len(line) && isWordChar(line[col]) {
		col++
	}
	for col < len(line) && !isWordChar(line[col]) {
		col++
	}
	e.setCursor(Pos{c.Line, col})
}

func cmdCReturn(e *Editor) {
	c := e.Cursor()
	if !e.Opt.Insert {
		// Overwrite mode: just move to the next line, adding one at EOF.
		if c.Line == e.Buf().LineCount()-1 {
			e.edit("", func() { e.Buf().Insert(Pos{c.Line, len(e.line())}, "\n") })
		}
		ind := 0
		if e.Opt.AutoIndent {
			ind = e.visCol(e.line(), len(leadingWS(e.line())))
		}
		e.setCursor(Pos{c.Line + 1, e.idxForVis(e.Buf().Line(c.Line+1), ind)})
		return
	}
	line := e.line()
	indent := ""
	if e.Opt.AutoIndent {
		ws := leadingWS(line)
		if c.Col < len(ws) {
			ws = ws[:c.Col]
		}
		indent = string(ws)
	} else if e.Opt.LeftMargin > 0 {
		indent = strings.Repeat(" ", e.Opt.LeftMargin)
	}
	e.edit("", func() {
		at := c
		if at.Col > len(line) {
			at.Col = len(line)
		}
		// Remove trailing spaces before the split point.
		start := at.Col
		for start > 0 && line[start-1] == ' ' && start > len(leadingWS(line)) {
			start--
		}
		if start < at.Col {
			e.Buf().Delete(Pos{at.Line, start}, at)
			at.Col = start
		}
		// Strip leading spaces from the text moved down when indenting.
		rest := e.Buf().Line(at.Line)[at.Col:]
		skip := 0
		if indent != "" {
			for skip < len(rest) && (rest[skip] == ' ' || rest[skip] == '\t') {
				skip++
			}
		}
		if skip > 0 {
			e.Buf().Delete(at, Pos{at.Line, at.Col + skip})
		}
		e.Win().Cursor = e.Buf().Insert(at, "\n"+indent)
	})
	e.Win().desiredVis = -1
}

func cmdBackspace(e *Editor) {
	c := e.Cursor()
	if c.Col == 0 {
		if c.Line == 0 {
			return
		}
		prevLen := len(e.Buf().Line(c.Line - 1))
		e.edit("", func() { e.Buf().Delete(Pos{c.Line - 1, prevLen}, Pos{c.Line, 0}) })
		e.setCursor(Pos{c.Line - 1, prevLen})
		return
	}
	if c.Col > len(e.line()) {
		e.setCursor(Pos{c.Line, c.Col - 1})
		return
	}
	e.edit("bs", func() {
		if e.Opt.Insert {
			e.Buf().Delete(Pos{c.Line, c.Col - 1}, c)
		} else {
			e.Buf().Delete(Pos{c.Line, c.Col - 1}, c)
			e.Buf().Insert(Pos{c.Line, c.Col - 1}, " ")
		}
	})
	e.setCursor(Pos{c.Line, c.Col - 1})
}

func cmdDelChar(e *Editor) {
	c := e.Cursor()
	line := e.line()
	if c.Col < len(line) {
		e.edit("del", func() { e.Buf().Delete(c, Pos{c.Line, c.Col + 1}) })
		return
	}
	if c.Line >= e.Buf().LineCount()-1 {
		return
	}
	e.edit("", func() {
		if c.Col > len(line) {
			e.Buf().Insert(Pos{c.Line, len(line)}, strings.Repeat(" ", c.Col-len(line)))
		}
		e.Buf().Delete(c, Pos{c.Line + 1, 0})
	})
}

func cmdMatchPairs(e *Editor) {
	c := e.Cursor()
	line := e.line()
	if c.Col >= len(line) {
		e.Error("Not on a bracket")
		return
	}
	pairs := map[rune]rune{'(': ')', '[': ']', '{': '}', '<': '>', ')': '(', ']': '[', '}': '{', '>': '<'}
	open := line[c.Col]
	close, ok := pairs[open]
	if !ok {
		e.Error("Not on a bracket")
		return
	}
	fwd := strings.ContainsRune("([{<", open)
	depth := 0
	b := e.Buf()
	l, col := c.Line, c.Col
	for {
		ln := b.Line(l)
		if col >= 0 && col < len(ln) {
			switch ln[col] {
			case open:
				depth++
			case close:
				depth--
				if depth == 0 {
					e.savePos()
					e.setCursor(Pos{l, col})
					return
				}
			}
		}
		if fwd {
			col++
			if col >= len(ln) {
				l++
				col = 0
				if l >= b.LineCount() {
					break
				}
			}
		} else {
			col--
			if col < 0 {
				l--
				if l < 0 {
					break
				}
				col = len(b.Line(l)) - 1
			}
		}
	}
	e.Error("Match not found")
}

func cmdWrapPara(e *Editor) {
	b := e.Buf()
	c := e.Cursor()
	isBlank := func(i int) bool { return strings.TrimSpace(string(b.Line(i))) == "" }
	if isBlank(c.Line) {
		// QEdit moves to the next paragraph.
		for c.Line < b.LineCount()-1 && isBlank(c.Line) {
			c.Line++
		}
		if isBlank(c.Line) {
			return
		}
	}
	start := c.Line
	end := c.Line
	for end+1 < b.LineCount() && !isBlank(end+1) {
		end++
	}
	first := b.Line(start)
	indent1 := string(leadingWS(first))
	indent2 := indent1
	if end > start {
		indent2 = string(leadingWS(b.Line(start + 1)))
	}
	if !e.Opt.AutoIndent && e.Opt.LeftMargin > 0 {
		indent1 = strings.Repeat(" ", e.Opt.LeftMargin)
		indent2 = indent1
	}
	var words []string
	for i := start; i <= end; i++ {
		words = append(words, strings.Fields(string(b.Line(i)))...)
	}
	var out []string
	cur := indent1
	curLen := e.visCol([]rune(cur), len([]rune(cur)))
	empty := true
	for _, w := range words {
		wl := len([]rune(w))
		if !empty && curLen+1+wl > e.Opt.RightMargin {
			out = append(out, cur)
			cur = indent2
			curLen = e.visCol([]rune(cur), len([]rune(cur)))
			empty = true
		}
		if !empty {
			cur += " "
			curLen++
		}
		cur += w
		curLen += wl
		empty = false
	}
	out = append(out, cur)
	e.edit("", func() {
		b.Delete(Pos{start, 0}, Pos{end, len(b.Line(end))})
		b.Insert(Pos{start, 0}, strings.Join(out, "\n"))
	})
	// Cursor goes to the line after the paragraph (like QEdit).
	next := start + len(out)
	if next >= b.LineCount() {
		next = b.LineCount() - 1
	}
	e.setCursor(Pos{next, 0})
}

// caseOp applies f to the block (if in this buffer) or to the word at cursor.
func (e *Editor) caseOp(f func(rune) rune) {
	mapStr := func(s string) string {
		r := []rune(s)
		for i := range r {
			r[i] = f(r[i])
		}
		return string(r)
	}
	if e.Block.Type != BlockNone && e.Block.Buf == e.Buf() {
		e.transformBlock(mapStr)
		return
	}
	c := e.Cursor()
	line := e.line()
	s, en := c.Col, c.Col
	for s > 0 && s <= len(line) && isWordChar(line[s-1]) {
		s--
	}
	for en < len(line) && isWordChar(line[en]) {
		en++
	}
	if s == en {
		return
	}
	e.edit("", func() {
		old := e.Buf().Delete(Pos{c.Line, s}, Pos{c.Line, en})
		e.Buf().Insert(Pos{c.Line, s}, mapStr(old))
	})
	e.setCursor(c)
}

func cmdAsciiChart(e *Editor) {
	items := make([]string, 0, 256)
	for i := 0; i < 256; i++ {
		r := rune(i)
		disp := string(r)
		if i < 32 {
			disp = "^" + string(rune('@'+i))
		} else if i == 127 {
			disp = "DEL"
		} else if i >= 128 && i < 160 {
			disp = "   "
		}
		items = append(items, fmt.Sprintf("%3d  %02X  %-3s", i, i, disp))
	}
	i := e.Pick("ASCII Chart", items, 65)
	if i >= 0 {
		e.InsertText(string(rune(i)))
	}
}

func cmdEditFile(e *Editor) {
	for _, f := range e.promptFile("File(s) to edit (Enter to browse):") {
		e.editSpec(f)
	}
}

// editSpec loads a file spec, opening the file explorer for wildcards and
// directories.
func (e *Editor) editSpec(spec string) bool {
	p := e.resolveSpec(spec)
	if p == "" {
		return false
	}
	e.rememberPos()
	if err := e.OpenFile(p); err != nil {
		e.Error("%v", err)
		return false
	}
	return true
}

func cmdSettings(e *Editor) {
	type opt struct {
		label string
		get   func() string
		set   func()
	}
	b2s := func(b bool) string {
		if b {
			return "On"
		}
		return "Off"
	}
	toggle := func(p *bool) func() { return func() { *p = !*p } }
	intSet := func(title string, p *int) func() {
		return func() {
			if n, ok := e.promptInt(title, *p); ok && n >= 0 {
				*p = n
			}
		}
	}
	opts := []opt{
		{"Insert mode", func() string { return b2s(e.Opt.Insert) }, toggle(&e.Opt.Insert)},
		{"Auto indent", func() string { return b2s(e.Opt.AutoIndent) }, toggle(&e.Opt.AutoIndent)},
		{"Word wrap", func() string { return b2s(e.Opt.WordWrap) }, toggle(&e.Opt.WordWrap)},
		{"Right margin", func() string { return strconv.Itoa(e.Opt.RightMargin) }, intSet("Right margin:", &e.Opt.RightMargin)},
		{"Left margin", func() string { return strconv.Itoa(e.Opt.LeftMargin) }, intSet("Left margin:", &e.Opt.LeftMargin)},
		{"Tab width", func() string { return strconv.Itoa(e.Opt.TabWidth) }, intSet("Tab width:", &e.Opt.TabWidth)},
		{"Expand tabs", func() string { return b2s(e.Opt.ExpandTabs) }, toggle(&e.Opt.ExpandTabs)},
		{"Keyboard layout", func() string { return e.Opt.Keymap }, func() {
			if e.vscode() {
				e.SetKeymap(KeymapQEdit)
			} else {
				e.SetKeymap(KeymapVSCode)
			}
		}},
		{"Mouse", func() string { return b2s(e.Opt.Mouse) }, func() { e.Opt.Mouse = !e.Opt.Mouse; e.applyMouse() }},
		{"Line numbers", func() string { return b2s(e.Opt.LineNumbers) }, toggle(&e.Opt.LineNumbers)},
		{"Show EOF marker", func() string { return b2s(e.Opt.ShowEOF) }, toggle(&e.Opt.ShowEOF)},
		{"Make .bak backups", func() string { return b2s(e.Opt.Backups) }, toggle(&e.Opt.Backups)},
		{"Escape opens menu", func() string { return b2s(e.Opt.EscMenu) }, toggle(&e.Opt.EscMenu)},
	}
	sel := 0
	for {
		items := make([]string, len(opts))
		for i, o := range opts {
			items[i] = fmt.Sprintf("%-20s %6s", o.label, o.get())
		}
		sel = e.Pick("Settings (Enter changes, saved on exit)", items, sel)
		if sel < 0 {
			if err := e.SaveSettings(); err != nil {
				e.Error("Saving settings: %v", err)
			}
			return
		}
		opts[sel].set()
		if e.Opt.TabWidth < 1 {
			e.Opt.TabWidth = 8
		}
	}
}
