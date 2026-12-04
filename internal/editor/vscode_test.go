// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package editor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func vsEditor(t *testing.T, text string) (*Editor, tcell.SimulationScreen) {
	e, s := newTestEditor(t, text)
	if err := e.SetKeymap(KeymapVSCode); err != nil {
		t.Fatal(err)
	}
	return e, s
}

func TestShiftSelectAndTypeOver(t *testing.T) {
	e, _ := vsEditor(t, "hello world\nsecond\n")
	keys(e, "Shift-Right", "Shift-Right", "Shift-Right", "Shift-Right", "Shift-Right")
	if bt, _, _ := e.blockText(); bt != "hello" {
		t.Fatalf("selection %q", bt)
	}
	keys(e, "text:bye")
	if got := text(e); got != "bye world\nsecond" {
		t.Fatalf("type over: %q", got)
	}
	if e.Block.Type != BlockNone {
		t.Fatal("selection should be gone")
	}
	// Selection across a line break, then Backspace deletes it.
	keys(e, "Shift-Down", "Backspace")
	if got := text(e); got != "byeond" {
		t.Fatalf("backspace selection: %q", got)
	}
}

func TestVSCodeClipboardKeys(t *testing.T) {
	e, _ := vsEditor(t, "one\ntwo\nthree\n")
	keys(e, "Ctrl-C", "Down", "Ctrl-V") // copy line, paste above "two"
	if got := text(e); got != "one\none\ntwo\nthree" {
		t.Fatalf("line copy/paste: %q", got)
	}
	if c := e.Cursor(); c.Line != 2 {
		t.Fatalf("cursor after line paste %+v", c)
	}
	keys(e, "Ctrl-X") // cut "two"
	if got := text(e); got != "one\none\nthree" {
		t.Fatalf("cut line: %q", got)
	}
	keys(e, "Ctrl-Z")
	if got := text(e); got != "one\none\ntwo\nthree" {
		t.Fatalf("undo: %q", got)
	}
	keys(e, "Ctrl-Y")
	if got := text(e); got != "one\none\nthree" {
		t.Fatalf("redo: %q", got)
	}
	// Select word, copy, paste over another selection.
	keys(e, "Ctrl-Home", "Ctrl-D", "Ctrl-C", "Ctrl-End", "Shift-Home", "Ctrl-V")
	if got := text(e); got != "one\none\none" {
		t.Fatalf("paste over selection: %q", got)
	}
}

func TestPlainMovementClearsSelection(t *testing.T) {
	e, _ := vsEditor(t, "abc\n")
	keys(e, "Shift-Right", "Right")
	if e.Block.Type != BlockNone {
		t.Fatal("vscode: movement should clear selection")
	}
	q, _ := newTestEditor(t, "abc\n")
	keys(q, "Shift-Right", "Right")
	if q.Block.Type == BlockNone {
		t.Fatal("qedit: blocks persist")
	}
	// VS Code: Right wraps to next line, no virtual space.
	e2, _ := vsEditor(t, "ab\ncd\n")
	keys(e2, "End", "Right")
	if c := e2.Cursor(); c != (Pos{1, 0}) {
		t.Fatalf("wrap right: %+v", c)
	}
	keys(e2, "Up", "End", "Down")
	if c := e2.Cursor(); c != (Pos{1, 2}) {
		t.Fatalf("down: %+v", c)
	}
}

func TestSelectAllLineAndTab(t *testing.T) {
	e, _ := vsEditor(t, "a\nb\nc\n")
	keys(e, "Ctrl-A")
	if bt, _, _ := e.blockText(); bt != "a\nb\nc" {
		t.Fatalf("select all %q", bt)
	}
	keys(e, "Tab")
	if got := text(e); got != "        a\n        b\n        c" {
		t.Fatalf("indent: %q", got)
	}
	keys(e, "Shift-Tab")
	if got := text(e); got != "a\nb\nc" {
		t.Fatalf("outdent: %q", got)
	}
	keys(e, "Escape", "Ctrl-Home", "Ctrl-L", "Ctrl-L")
	if bt, _, _ := e.blockText(); bt != "a\nb\n" {
		t.Fatalf("select line x2 %q", bt)
	}
}

func TestMoveCopyLinesAndComment(t *testing.T) {
	e, _ := newTestEditor(t, "a\nb\nc\n")
	keys(e, "Alt-Down")
	if got := text(e); got != "b\na\nc" {
		t.Fatalf("move down: %q", got)
	}
	keys(e, "Alt-Up")
	if got := text(e); got != "a\nb\nc" {
		t.Fatalf("move up: %q", got)
	}
	keys(e, "Alt-Shift-Down")
	if got := text(e); got != "a\na\nb\nc" || e.Cursor().Line != 1 {
		t.Fatalf("copy down: %q %+v", got, e.Cursor())
	}
	e.Buf().Filename = "x.go"
	keys(e, "Ctrl-_")
	if got := text(e); got != "a\n// a\nb\nc" {
		t.Fatalf("comment: %q", got)
	}
	keys(e, "Ctrl-_")
	if got := text(e); got != "a\na\nb\nc" {
		t.Fatalf("uncomment: %q", got)
	}
}

func TestMouseClickDragAndWheel(t *testing.T) {
	e, s := vsEditor(t, "hello world\nsecond line\nthird\n")
	e.ensureVisible()
	g := e.gutter(e.Win())
	// Click at "w" of world (row 1 = first text row).
	e.HandleMouse(tcell.NewEventMouse(g+6, 1, tcell.Button1, 0))
	e.HandleMouse(tcell.NewEventMouse(g+6, 1, tcell.ButtonNone, 0))
	if c := e.Cursor(); c != (Pos{0, 6}) {
		t.Fatalf("click: %+v", c)
	}
	// Drag from (0,0) to (1,6).
	e.HandleMouse(tcell.NewEventMouse(g, 1, tcell.Button1, 0))
	e.HandleMouse(tcell.NewEventMouse(g+6, 2, tcell.Button1, 0))
	e.HandleMouse(tcell.NewEventMouse(g+6, 2, tcell.ButtonNone, 0))
	if bt, _, _ := e.blockText(); bt != "hello world\nsecond" {
		t.Fatalf("drag selection %q", bt)
	}
	// Clicking far right of a line puts the cursor at its end.
	e.HandleMouse(tcell.NewEventMouse(70, 3, tcell.Button1, 0))
	e.HandleMouse(tcell.NewEventMouse(70, 3, tcell.ButtonNone, 0))
	if c := e.Cursor(); c != (Pos{2, 5}) || e.Block.Type != BlockNone {
		t.Fatalf("click past end: %+v block=%v", c, e.Block.Type)
	}
	_ = s
}

func TestContextMenu(t *testing.T) {
	e, s := vsEditor(t, "alpha beta\n")
	e.ensureVisible()
	g := e.gutter(e.Win())
	// Right-click on "beta", choose "Copy line" with its hotkey.
	s.InjectKey(tcell.KeyRune, 'c', 0)
	e.HandleMouse(tcell.NewEventMouse(g+7, 1, tcell.Button2, 0))
	if e.Scrap != "alpha beta\n" || e.ScrapType != BlockLine {
		t.Fatalf("scrap %q %v", e.Scrap, e.ScrapType)
	}
	if c := e.Cursor(); c != (Pos{0, 7}) {
		t.Fatalf("right click moves cursor: %+v", c)
	}
	items := e.contextItems()
	labels := []string{}
	for _, it := range items {
		if !it.Sep {
			_, l := hotkey(it.Label)
			labels = append(labels, l)
		}
	}
	joined := strings.Join(labels, "|")
	for _, want := range []string{"Cut line", "Copy line", "Paste", "Select all", "Undo", `Find "beta"`, "Toggle comment"} {
		if !strings.Contains(joined, want) {
			t.Errorf("context menu lacks %q: %s", want, joined)
		}
	}
	// With a selection the labels change.
	keys(e, "Ctrl-D")
	items = e.contextItems()
	if _, l := hotkey(items[0].Label); l != "Cut" {
		t.Fatalf("first item with selection: %q", l)
	}
}

func TestBracketedPasteReplacesSelection(t *testing.T) {
	e, _ := vsEditor(t, "abc\n")
	keys(e, "Shift-Right")
	e.PasteText("X\r\nY")
	if got := text(e); got != "X\nYbc" {
		t.Fatalf("paste: %q", got)
	}
}

func TestSettingsPersistAndKeymapSwitch(t *testing.T) {
	e, _ := newTestEditor(t, "x\n")
	e.UserBind("Alt-T", Binding{Cmd: "BegFile"})
	e.Opt.LineNumbers = false
	e.SetKeymap(KeymapVSCode)
	if b := e.keymap["Ctrl-C"]; b.Cmd != "Copy" {
		t.Fatalf("vscode Ctrl-C = %+v", b)
	}
	if b := e.keymap["Alt-T"]; b.Cmd != "BegFile" {
		t.Fatal("script binding lost on keymap switch")
	}
	if err := e.SaveSettings(); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(ConfigDir(), "settings.json"))
	if !strings.Contains(string(data), `"keymap": "vscode"`) {
		t.Fatalf("settings file: %s", data)
	}
	dir := ConfigDir()
	e2, _ := newTestEditor(t, "")
	t.Setenv("KOOPEREDIT_HOME", dir) // read e's settings
	if err := e2.LoadSettings(); err != nil {
		t.Fatal(err)
	}
	if !e2.vscode() || e2.Opt.LineNumbers {
		t.Fatalf("loaded %+v", e2.Opt)
	}
	if b := e2.keymap["Ctrl-K B"]; b.Cmd != "" {
		t.Fatalf("QEdit binding leaked into vscode map: %+v", b)
	}
}

func TestCursorIsWhite(t *testing.T) {
	e, s := newTestEditor(t, "x\n")
	e.drawAll()
	_, _, vis := s.GetCursor()
	if !vis {
		t.Fatal("cursor hidden")
	}
	if cursorWhite != tcell.NewRGBColor(255, 255, 255) {
		t.Fatal("cursor colour should be white")
	}
}
