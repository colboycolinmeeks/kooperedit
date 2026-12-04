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

func newTestEditor(t *testing.T, text string) (*Editor, tcell.SimulationScreen) {
	t.Helper()
	t.Setenv("KOOPEREDIT_HOME", t.TempDir())
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	s.SetSize(80, 25)
	e := New(s)
	e.InitScripting()
	p := filepath.Join(t.TempDir(), "test.txt")
	os.WriteFile(p, []byte(text), 0o644)
	if err := e.OpenFile(p); err != nil {
		t.Fatal(err)
	}
	e.layout()
	return e, s
}

// keys sends key names (e.g. "Alt-L", "Ctrl-K B", "hello" as text via "text:").
func keys(e *Editor, ks ...string) {
	for _, k := range ks {
		if strings.HasPrefix(k, "text:") {
			for _, r := range k[5:] {
				e.HandleKey(tcell.NewEventKey(tcell.KeyRune, r, 0))
			}
			continue
		}
		mk, ok := keyFromName(NormalizeKeySpec(k))
		if !ok {
			panic("bad key " + k)
		}
		for _, m := range mk {
			e.HandleKey(tcell.NewEventKey(m.Key, m.Rune, m.Mod))
		}
	}
}

func text(e *Editor) string { return strings.TrimSuffix(e.Buf().Text(), "\n") }

func TestTypingAndUndo(t *testing.T) {
	e, _ := newTestEditor(t, "")
	keys(e, "text:hello", "Enter", "text:  world")
	if got := text(e); got != "hello\n  world" {
		t.Fatalf("got %q", got)
	}
	keys(e, "Enter", "text:x")
	if got := text(e); got != "hello\n  world\n  x" {
		t.Fatalf("autoindent: got %q", got)
	}
	keys(e, "Alt-Backspace", "Alt-Backspace", "Alt-Backspace")
	if got := text(e); got != "hello\n" {
		t.Fatalf("undo: got %q", got)
	}
	e.Exec("Redo")
	if got := text(e); got != "hello\n  world" {
		t.Fatalf("redo: got %q", got)
	}
}

func TestWordStarMovementAndDelete(t *testing.T) {
	e, _ := newTestEditor(t, "one two three\nfour\nfive\n")
	keys(e, "Ctrl-F", "Ctrl-T")
	if got := text(e); got != "one three\nfour\nfive" {
		t.Fatalf("DelRtWord: %q", got)
	}
	keys(e, "Ctrl-X", "Ctrl-Y")
	if got := text(e); got != "one three\nfive" {
		t.Fatalf("DelLine: %q", got)
	}
	keys(e, "Ctrl-U")
	if got := text(e); got != "one three\nfour\nfive" {
		t.Fatalf("UnKill: %q", got)
	}
	keys(e, "Ctrl-Q C")
	if c := e.Cursor(); c.Line != 2 || c.Col != 4 {
		t.Fatalf("EndFile cursor %+v", c)
	}
}

func TestLineBlockCopyMove(t *testing.T) {
	e, _ := newTestEditor(t, "a\nb\nc\nd\n")
	keys(e, "Alt-L", "Down", "Alt-L") // mark a,b
	keys(e, "Ctrl-Q C", "Alt-C")      // copy after d
	if got := text(e); got != "a\nb\nc\nd\na\nb" {
		t.Fatalf("copy: %q", got)
	}
	keys(e, "Ctrl-Q R", "Alt-M") // move the copy back after "a"
	if got := text(e); got != "a\na\nb\nb\nc\nd" {
		t.Fatalf("move: %q", got)
	}
	keys(e, "Alt-G")
	if got := text(e); got != "a\nb\nc\nd" {
		t.Fatalf("delete: %q", got)
	}
}

func TestCharAndColumnBlocks(t *testing.T) {
	e, _ := newTestEditor(t, "hello world\nabcdefghij\n0123456789\n")
	// Char block "world"
	keys(e, "Ctrl-F", "Alt-A", "End", "Left", "Alt-A")
	bt, _, _ := e.blockText()
	if bt != "world" {
		t.Fatalf("char block %q", bt)
	}
	keys(e, "Home", "Alt-C")
	if got := text(e); !strings.HasPrefix(got, "worldhello world") {
		t.Fatalf("char copy %q", got)
	}
	e.Exec("Undo")
	// Column block cols 2-3 of lines 2-3
	keys(e, "Alt-U", "Down", "Right", "Right", "Alt-K", "Down", "Right", "Alt-K")
	bt, _, _ = e.blockText()
	if bt != "cd\n23" {
		t.Fatalf("column block %q", bt)
	}
	keys(e, "Alt-G")
	if got := text(e); got != "hello world\nabefghij\n01456789" {
		t.Fatalf("column delete %q", got)
	}
}

func TestFindReplace(t *testing.T) {
	e, _ := newTestEditor(t, "foo bar foo\nFoo baz\n")
	e.find = findState{pattern: "foo", replace: "qux", opts: "GIN", replMode: true, valid: true}
	e.doFind(false)
	if got := text(e); got != "qux bar qux\nqux baz" {
		t.Fatalf("replace: %q", got)
	}
	e.find = findState{pattern: "ba(.)", replace: "<$1>", opts: "GNX", replMode: true, valid: true}
	e.doFind(false)
	if got := text(e); got != "qux <r> qux\nqux <z>" {
		t.Fatalf("regex replace: %q", got)
	}
	e.find = findState{pattern: "qux", opts: "G", valid: true}
	e.doFind(false)
	keys(e, "Ctrl-L", "Ctrl-L")
	if c := e.Cursor(); c.Line != 1 || c.Col != 0 {
		t.Fatalf("repeat find cursor %+v", c)
	}
}

func TestMacro(t *testing.T) {
	e, s := newTestEditor(t, "a\nb\nc\n")
	// Record on scrap: End, type "!", Down
	s.InjectKey(tcell.KeyEnter, 0, 0) // answer "assign to key" with Enter = scrap
	keys(e, "Ctrl-K M")
	keys(e, "End", "text:!", "Down", "Home", "Ctrl-K M")
	// The simulated recordBuf is only filled from screen events, so record
	// the macro manually for the test.
	if !strings.HasPrefix(text(e), "a!") {
		t.Fatalf("recording should still execute: %q", text(e))
	}
	e.macros["scrap"] = []macroKey{{tcell.KeyEnd, 0, 0}, {tcell.KeyRune, '!', 0}, {tcell.KeyDown, 0, 0}}
	keys(e, "Ctrl-K P", "Ctrl-K P")
	if got := text(e); got != "a!\nb!\nc!" {
		t.Fatalf("macro: %q", got)
	}
}

func TestWrapPara(t *testing.T) {
	e, _ := newTestEditor(t, "the quick brown fox jumps over the lazy dog the quick brown fox jumps\nover\n\nnext\n")
	e.Opt.RightMargin = 20
	e.Exec("WrapPara")
	want := "the quick brown fox\njumps over the lazy\ndog the quick brown\nfox jumps over\n\nnext"
	if got := text(e); got != want {
		t.Fatalf("wrap:\n%s", got)
	}
}

func TestWordWrapWhileTyping(t *testing.T) {
	e, _ := newTestEditor(t, "")
	e.Opt.WordWrap = true
	e.Opt.RightMargin = 10
	keys(e, "text:hello there world")
	if got := text(e); got != "hello\nthere\nworld" {
		t.Fatalf("wordwrap: %q", got)
	}
}

func TestJavaScript(t *testing.T) {
	e, _ := newTestEditor(t, "line one\nline two\n")
	_, err := e.script.Eval(`
		editor.goto(2, 1);
		editor.insert(">> ");
		editor.setLine(1, editor.line(1).toUpperCase());
		editor.bindKey("Alt-T", function(){ editor.insert("T!"); });
		editor.addCommand("Shout", "", function(){ editor.setText(editor.text() + "\n!!"); });
	`)
	if err != nil {
		t.Fatal(err)
	}
	if got := text(e); got != "LINE ONE\n>> line two" {
		t.Fatalf("js edit: %q", got)
	}
	keys(e, "Alt-T")
	e.Exec("Shout")
	if got := text(e); got != "LINE ONE\n>> T!line two\n!!" {
		t.Fatalf("js bind: %q", got)
	}
	// A whole script call is one undo step.
	e.Exec("Undo")
	if got := text(e); got != "LINE ONE\n>> T!line two" {
		t.Fatalf("js undo: %q", got)
	}
	v, err := e.script.Eval(`editor.cursor().line + "," + editor.lineCount()`)
	if err != nil || v == "" {
		t.Fatalf("eval: %v %v", v, err)
	}
	if _, err := e.script.Eval(`editor.setLine(99, "x")`); err == nil {
		t.Fatal("expected range error")
	}
}

func TestJSReplaceBlockFilter(t *testing.T) {
	e, _ := newTestEditor(t, "c\nb\na\nz\n")
	keys(e, "Alt-L", "Down", "Down", "Alt-L")
	if _, err := e.script.Eval(`editor.replaceBlock(function(t){ return t.split("\n").sort().join("\n"); })`); err != nil {
		t.Fatal(err)
	}
	if got := text(e); got != "a\nb\nc\nz" {
		t.Fatalf("filter: %q", got)
	}
}

func TestSaveAndLoad(t *testing.T) {
	e, _ := newTestEditor(t, "x\n")
	keys(e, "text:y", "Ctrl-K S")
	data, _ := os.ReadFile(e.Buf().Filename)
	if string(data) != "yx\n" || e.Buf().Modified {
		t.Fatalf("saved %q modified=%v", data, e.Buf().Modified)
	}
}

func TestRendering(t *testing.T) {
	e, s := newTestEditor(t, "hello\tworld\n")
	e.ensureVisible()
	e.drawAll()
	cells, w, _ := s.GetContents()
	row := func(y int) string {
		var sb strings.Builder
		for x := 0; x < w; x++ {
			c := cells[y*w+x]
			if len(c.Runes) > 0 {
				sb.WriteRune(c.Runes[0])
			}
		}
		return sb.String()
	}
	if !strings.HasPrefix(row(0), " L 1") {
		t.Fatalf("status: %q", row(0))
	}
	if !strings.HasPrefix(row(1), "  1 hello   world") {
		t.Fatalf("line numbers + tab expansion: %q", row(1))
	}
	if !strings.HasPrefix(row(2), "    <*** End of File ***>") {
		t.Fatalf("eof: %q", row(2))
	}
	fg, bg, _ := cells[1*w+4].Style.Decompose()
	if fg != tcell.PaletteColor(231) {
		t.Fatalf("text should be white (231), got %v", fg)
	}
	if bg != tcell.PaletteColor(21) {
		t.Fatalf("text background should be primary blue (21), got %v", bg)
	}
	// Cursor sits after the gutter.
	if x, _, _ := s.GetCursor(); x != 4 {
		t.Fatalf("cursor x with gutter = %d", x)
	}

	e.Exec("ToggleLineNumbers")
	e.drawAll()
	cells, w, _ = s.GetContents()
	if !strings.HasPrefix(row(1), "hello   world") {
		t.Fatalf("numbers off: %q", row(1))
	}
	if x, _, _ := s.GetCursor(); x != 0 {
		t.Fatalf("cursor x without gutter = %d", x)
	}
	e.Exec("ToggleLineNumbers")
	if !e.Opt.LineNumbers {
		t.Fatal("toggle back on failed")
	}
}

func TestKeyNames(t *testing.T) {
	cases := map[string]string{
		"ctrl+k b": "Ctrl-K B", "alt-x": "Alt-X", "^Q F": "Ctrl-Q F", "Ctrl-K Ctrl-B": "Ctrl-K B",
		"f1": "F1", "ctrl-pgup": "Ctrl-PgUp", "shift+tab": "Shift-Tab",
	}
	for in, want := range cases {
		if got := NormalizeKeySpec(in); got != want {
			t.Errorf("%q -> %q want %q", in, got, want)
		}
	}
	if n := KeyName(tcell.NewEventKey(tcell.KeyCtrlK, 'k', tcell.ModCtrl)); n != "Ctrl-K" {
		t.Errorf("ctrl-k name %q", n)
	}
	if n := KeyName(tcell.NewEventKey(tcell.KeyRune, 'x', tcell.ModAlt)); n != "Alt-X" {
		t.Errorf("alt-x name %q", n)
	}
}

func TestMenuHotkeysUnique(t *testing.T) {
	e, _ := newTestEditor(t, "")
	seen := map[rune]string{}
	for _, m := range e.menus {
		hk, _ := hotkey(m.Title)
		if o, ok := seen[hk]; ok {
			t.Errorf("menu hotkey %c used by %s and %s", hk, o, m.Title)
		}
		seen[hk] = m.Title
		items := map[rune]string{}
		for _, it := range m.Items {
			if it.Sep {
				continue
			}
			if e.commands[strings.ToLower(it.Cmd)] == nil {
				t.Errorf("menu %s item %s: unknown command %s", m.Title, it.Label, it.Cmd)
			}
			hk, _ := hotkey(it.Label)
			if hk == 0 {
				continue
			}
			if o, ok := items[hk]; ok {
				t.Errorf("menu %s: hotkey %c used by %q and %q", m.Title, hk, o, it.Label)
			}
			items[hk] = it.Label
		}
	}
	for k, b := range e.keymap {
		if b.Fn == nil && e.commands[strings.ToLower(b.Cmd)] == nil {
			t.Errorf("key %s bound to unknown command %s", k, b.Cmd)
		}
	}
}

func makeTree(t *testing.T) string {
	t.Helper()
	d := t.TempDir()
	os.MkdirAll(filepath.Join(d, "sub"), 0o755)
	os.WriteFile(filepath.Join(d, "a.txt"), []byte("A\n"), 0o644)
	os.WriteFile(filepath.Join(d, "z.go"), []byte("Z\n"), 0o644)
	os.WriteFile(filepath.Join(d, ".hidden"), []byte("H\n"), 0o644)
	os.WriteFile(filepath.Join(d, "sub", "b.go"), []byte("B\n"), 0o644)
	return d
}

func inject(s tcell.SimulationScreen, ks ...tcell.Key) {
	for _, k := range ks {
		s.InjectKey(k, 0, 0)
	}
}

func TestBrowseIntoDirectory(t *testing.T) {
	e, s := newTestEditor(t, "")
	d := makeTree(t)
	// Starts on "sub" (first entry after ".."); Enter goes in, Enter opens b.go.
	inject(s, tcell.KeyEnter, tcell.KeyEnter)
	if got := e.BrowseFile("t", d, "*"); got != filepath.Join(d, "sub", "b.go") {
		t.Fatalf("got %q", got)
	}
}

func TestBrowseParentAndTypeahead(t *testing.T) {
	e, s := newTestEditor(t, "")
	d := makeTree(t)
	// Start in sub, Backspace to parent (cursor lands on "sub"), type "z", Enter.
	inject(s, tcell.KeyBackspace2)
	s.InjectKey(tcell.KeyRune, 'z', 0)
	inject(s, tcell.KeyEnter)
	if got := e.BrowseFile("t", filepath.Join(d, "sub"), "*"); got != filepath.Join(d, "z.go") {
		t.Fatalf("got %q", got)
	}
}

func TestBrowseEntriesAndFilter(t *testing.T) {
	d := makeTree(t)
	names := func(l []browseEntry) string {
		var n []string
		for _, x := range l {
			n = append(n, x.name)
		}
		return strings.Join(n, ",")
	}
	l, _ := readDirEntries(d, "*", false)
	if got := names(l); got != "..,sub,a.txt,z.go" {
		t.Fatalf("entries %q", got)
	}
	l, _ = readDirEntries(d, "*.go", true)
	if got := names(l); got != "..,sub,z.go" {
		t.Fatalf("filtered %q", got)
	}
}

func TestEmptyFilePromptOpensBrowser(t *testing.T) {
	e, s := newTestEditor(t, "")
	d := makeTree(t)
	os.WriteFile(filepath.Join(d, "sub", "b.go"), []byte("B\n"), 0o644)
	e.Buf().Filename = filepath.Join(d, "current.txt") // browser starts here
	// Enter on empty prompt -> browser; Enter into "sub"; Enter on b.go.
	inject(s, tcell.KeyEnter, tcell.KeyEnter, tcell.KeyEnter)
	e.Exec("EditFile")
	if e.Buf().Filename != filepath.Join(d, "sub", "b.go") || text(e) != "B" {
		t.Fatalf("opened %q %q", e.Buf().Filename, text(e))
	}
}

// TestSaveKeepsPermissions checks that saving (and the .bak backup) keep a
// private file private.
func TestSaveKeepsPermissions(t *testing.T) {
	e, _ := newTestEditor(t, "secret\n")
	name := e.Buf().Filename
	os.Chmod(name, 0o600)
	os.WriteFile(name+".bak", []byte("old"), 0o644) // a stale, readable backup
	e.Opt.Backups = true
	e.InsertText("more ")
	if !e.Exec("SaveFile") || e.msgErr {
		t.Fatalf("save failed: %s", e.message)
	}
	for _, p := range []string{name, name + ".bak"} {
		st, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		if st.Mode().Perm() != 0o600 {
			t.Errorf("%s: mode %v, want 0600", filepath.Base(p), st.Mode().Perm())
		}
	}
	if data, _ := os.ReadFile(name + ".bak"); string(data) != "secret\n" {
		t.Errorf("backup holds %q", data)
	}
}
