// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package editor

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/dop251/goja"
)

// ConfigDir is where init.js, scripts/ and macros.json live.
func ConfigDir() string {
	if d := os.Getenv("KOOPEREDIT_HOME"); d != "" {
		return d
	}
	if d := os.Getenv("XDG_CONFIG_HOME"); d != "" {
		return filepath.Join(d, "kooperedit")
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".config", "kooperedit")
}

func ConfigPath(name string) string { return filepath.Join(ConfigDir(), name) }

// Script embeds a JavaScript (ES5.1+) runtime exposing the editor API.
type Script struct {
	e  *Editor
	rt *goja.Runtime

	// watchdog: stops runaway scripts (e.g. an infinite loop) after
	// Opt.ScriptTimeout seconds of running time.
	depth int
	timer *time.Timer
	limit time.Duration
}

// guard runs f with the watchdog armed (only for the outermost call).
func (s *Script) guard(f func() (goja.Value, error)) (goja.Value, error) {
	s.depth++
	if s.depth == 1 {
		s.limit = time.Duration(s.e.Opt.ScriptTimeout) * time.Second
		if s.limit > 0 {
			lim := s.limit
			s.timer = time.AfterFunc(lim, func() {
				s.rt.Interrupt(fmt.Sprintf("script stopped after running for %v (infinite loop?)", lim))
			})
		}
	}
	defer func() {
		s.depth--
		if s.depth == 0 {
			if s.timer != nil {
				s.timer.Stop()
				s.timer = nil
			}
			s.rt.ClearInterrupt()
		}
	}()
	return f()
}

// pause/resume stop the watchdog while the editor waits for input.
func (s *Script) pause() {
	if s.timer != nil {
		s.timer.Stop()
	}
}

func (s *Script) resume() {
	if s.timer != nil {
		s.timer.Reset(s.limit)
	}
}

func (e *Editor) InitScripting() *Script {
	s := &Script{e: e, rt: goja.New()}
	e.script = s
	s.install()
	return s
}

func (s *Script) throw(format string, a ...any) {
	panic(s.rt.NewGoError(fmt.Errorf(format, a...)))
}

// call invokes a JS function as one undoable unit, reporting errors.
func (s *Script) call(fn goja.Callable, args ...goja.Value) goja.Value {
	e := s.e
	var b *Buffer
	if len(e.Windows) > 0 {
		b = e.Buf()
		b.BeginGroup("", e.Cursor())
	}
	defer func() {
		if b != nil {
			cur := Pos{}
			if len(e.Windows) > 0 {
				cur = e.Cursor()
			}
			b.EndGroup(cur)
		}
	}()
	v, err := s.guard(func() (goja.Value, error) { return fn(goja.Undefined(), args...) })
	if err != nil {
		e.Error("Script error: %v", trimJSErr(err))
		return nil
	}
	return v
}

func trimJSErr(err error) string {
	msg := err.Error()
	if ex, ok := err.(*goja.Exception); ok {
		msg = ex.Error()
	}
	return strings.TrimSpace(msg)
}

func (s *Script) RunFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	_, err = s.guard(func() (goja.Value, error) { return s.rt.RunScript(path, string(data)) })
	if err != nil {
		return fmt.Errorf("%s: %s", filepath.Base(path), trimJSErr(err))
	}
	return nil
}

func (s *Script) Eval(src string) (string, error) {
	var b *Buffer
	if len(s.e.Windows) > 0 {
		b = s.e.Buf()
		b.BeginGroup("", s.e.Cursor())
		defer func() { b.EndGroup(s.e.Cursor()) }()
	}
	v, err := s.guard(func() (goja.Value, error) { return s.rt.RunString(src) })
	if err != nil {
		return "", fmt.Errorf("%s", trimJSErr(err))
	}
	if v == nil || goja.IsUndefined(v) {
		return "", nil
	}
	return v.String(), nil
}

// LoadStartup runs init.js and then every *.js file in scripts/.
func (s *Script) LoadStartup() error {
	var errs []string
	if _, err := os.Stat(ConfigPath("init.js")); err == nil {
		if err := s.RunFile(ConfigPath("init.js")); err != nil {
			errs = append(errs, err.Error())
		}
	}
	files, _ := filepath.Glob(filepath.Join(ConfigDir(), "scripts", "*.js"))
	sort.Strings(files)
	for _, f := range files {
		if err := s.RunFile(f); err != nil {
			errs = append(errs, err.Error())
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("%s", strings.Join(errs, "; "))
	}
	return nil
}

func (s *Script) toBinding(v goja.Value) Binding {
	if fn, ok := goja.AssertFunction(v); ok {
		return Binding{Fn: func() { s.call(fn) }}
	}
	return Binding{Cmd: v.String()}
}

func (s *Script) install() {
	e, rt := s.e, s.rt
	ed := rt.NewObject()
	set := func(name string, v any) { ed.Set(name, v) }
	// printf writes its arguments (space separated) to the output pane in
	// the script workspace, or to the status line otherwise.
	printf := func(call goja.FunctionCall) goja.Value {
		var parts []string
		for _, a := range call.Arguments {
			if o, ok := a.(*goja.Object); ok && (o.ClassName() == "Object" || o.ClassName() == "Array") {
				if j, err := json.Marshal(o.Export()); err == nil {
					parts = append(parts, string(j))
					continue
				}
			}
			parts = append(parts, a.String())
		}
		e.Print(strings.Join(parts, " "))
		return goja.Undefined()
	}

	needWin := func() {
		if len(e.Windows) == 0 {
			s.throw("no file is open")
		}
	}
	lineArg := func(n int) int {
		needWin()
		if n < 1 || n > e.Buf().LineCount() {
			s.throw("line %d out of range (1..%d)", n, e.Buf().LineCount())
		}
		return n - 1
	}

	// --- text access (lines and columns are 1-based, like the status line)
	set("insert", func(text string) { needWin(); e.InsertText(text) })
	set("text", func() string { needWin(); return strings.TrimSuffix(e.Buf().Text(), "\n") })
	set("setText", func(text string) {
		needWin()
		b := e.Buf()
		e.edit("", func() {
			last := b.LineCount() - 1
			b.Delete(Pos{0, 0}, Pos{last, len(b.Line(last))})
			b.Insert(Pos{0, 0}, text)
		})
		e.setCursor(e.Cursor())
	})
	set("line", func(call goja.FunctionCall) goja.Value {
		needWin()
		n := e.Cursor().Line
		if len(call.Arguments) > 0 {
			n = lineArg(int(call.Argument(0).ToInteger()))
		}
		return rt.ToValue(string(e.Buf().Line(n)))
	})
	set("setLine", func(n int, text string) {
		i := lineArg(n)
		e.edit("", func() { e.Buf().ReplaceLine(i, text) })
	})
	set("insertLine", func(n int, text string) {
		needWin()
		if n < 1 {
			n = 1
		}
		e.edit("", func() { insertLines(e.Buf(), n-1, text+"\n") })
	})
	set("deleteLine", func(n int) {
		i := lineArg(n)
		e.edit("", func() { e.Buf().DeleteLines(i, i) })
		e.fixupAfterEdit()
	})
	set("lineCount", func() int { needWin(); return e.Buf().LineCount() })
	set("lines", func() []string {
		needWin()
		b := e.Buf()
		out := make([]string, b.LineCount())
		for i := range out {
			out[i] = string(b.Line(i))
		}
		return out
	})
	set("setLines", func(lines []string) {
		needWin()
		b := e.Buf()
		e.edit("", func() {
			last := b.LineCount() - 1
			b.Delete(Pos{0, 0}, Pos{last, len(b.Line(last))})
			b.Insert(Pos{0, 0}, strings.Join(lines, "\n"))
		})
		e.setCursor(e.Cursor())
	})
	set("newDocument", func(call goja.FunctionCall) goja.Value {
		text := call.Argument(0).String()
		name := ""
		if len(call.Arguments) > 1 && !goja.IsUndefined(call.Argument(1)) {
			name = call.Argument(1).String()
		}
		b := NewBuffer("")
		if name != "" {
			p := expandHome(name)
			if !filepath.IsAbs(p) {
				dir := cwd()
				if len(e.Windows) > 0 && e.Buf().Filename != "" {
					dir = filepath.Dir(e.Buf().Filename)
				}
				p = filepath.Join(dir, p)
			}
			b.Filename = p
		}
		b.SetText(text)
		b.Modified = true
		e.Buffers = append(e.Buffers, b)
		e.rememberPos()
		e.showBuffer(b)
		if e.ws.active && e.win == 0 {
			e.ws.lastTgt = b
		}
		return goja.Undefined()
	})
	set("print", func(call goja.FunctionCall) goja.Value { return printf(call) })
	set("clearOutput", func() { e.clearOutput() })
	set("inWorkspace", func() bool { return e.ws.active })
	set("cursor", func() map[string]any {
		needWin()
		c := e.Cursor()
		return map[string]any{"line": c.Line + 1, "col": c.Col + 1, "column": e.cursorVis() + 1}
	})
	set("goto", func(call goja.FunctionCall) goja.Value {
		needWin()
		l := int(call.Argument(0).ToInteger())
		c := 1
		if len(call.Arguments) > 1 {
			c = int(call.Argument(1).ToInteger())
		}
		e.setCursor(Pos{l - 1, c - 1})
		e.ensureVisible()
		return goja.Undefined()
	})
	set("wordAtCursor", func() string {
		needWin()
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
	})

	// --- commands & keys
	set("exec", func(name string) bool { return e.Exec(name) })
	set("commands", func() []string { return e.CommandNames() })
	set("keys", func(keys []string) { e.PlayKeys(keys) })
	set("bindKey", func(spec string, v goja.Value) { e.UserBind(spec, s.toBinding(v)) })
	set("unbindKey", func(spec string) { e.UserUnbind(spec) })
	set("keymap", func(call goja.FunctionCall) goja.Value {
		if len(call.Arguments) > 0 {
			if err := e.SetKeymap(call.Argument(0).String()); err != nil {
				s.throw("%v", err)
			}
		}
		return rt.ToValue(e.Opt.Keymap)
	})
	set("addCommand", func(name, desc string, fn goja.Value) {
		f, ok := goja.AssertFunction(fn)
		if !ok {
			s.throw("addCommand: third argument must be a function")
		}
		e.addCmd(name, desc, func(*Editor) { s.call(f) })
	})
	set("addMenuItem", func(menu, label string, v goja.Value) {
		b := s.toBinding(v)
		e.AddMenuItem(menu, &MenuItem{Label: label, Cmd: b.Cmd, Fn: b.Fn})
	})
	set("on", func(event string, fn goja.Value) {
		f, ok := goja.AssertFunction(fn)
		if !ok {
			s.throw("on: second argument must be a function")
		}
		switch strings.ToLower(event) {
		case "save":
			e.saveHooks = append(e.saveHooks, func(n string) { s.call(f, rt.ToValue(n)) })
		case "open":
			e.openHooks = append(e.openHooks, func(n string) { s.call(f, rt.ToValue(n)) })
		case "key":
			e.keyHooks = append(e.keyHooks, func(k string) bool {
				v := s.call(f, rt.ToValue(k))
				return v != nil && v.ToBoolean()
			})
		default:
			s.throw("unknown event %q (save, open, key)", event)
		}
	})

	// --- UI
	set("message", func(msg string) { e.Message("%s", msg) })
	set("error", func(msg string) { e.Error("%s", msg) })
	set("prompt", func(call goja.FunctionCall) goja.Value {
		title := call.Argument(0).String()
		def := ""
		if len(call.Arguments) > 1 && !goja.IsUndefined(call.Argument(1)) {
			def = call.Argument(1).String()
		}
		v, ok := e.Prompt(title, def, "js:"+title)
		if !ok {
			return goja.Null()
		}
		return rt.ToValue(v)
	})
	set("ask", func(msg, chars string) goja.Value {
		r := e.Ask(msg, chars)
		if r == 0 {
			return goja.Null()
		}
		return rt.ToValue(string(r))
	})
	set("yesno", func(msg string) goja.Value {
		switch e.YesNo(msg) {
		case 'Y':
			return rt.ToValue(true)
		case 'N':
			return rt.ToValue(false)
		}
		return goja.Null()
	})
	set("pick", func(title string, items []string) int { return e.Pick(title, items, 0) })
	set("showText", func(title string, v goja.Value) {
		var lines []string
		if err := rt.ExportTo(v, &lines); err != nil || v.ExportType().Kind().String() == "string" {
			lines = strings.Split(v.String(), "\n")
		}
		e.ShowText(title, lines)
	})
	set("redraw", func() { e.ensureVisible(); e.drawAll() })

	// --- files
	set("filename", func() string { needWin(); return e.Buf().Filename })
	set("modified", func() bool { needWin(); return e.Buf().Modified })
	set("files", func() []string {
		var out []string
		for _, b := range e.Buffers {
			out = append(out, b.Filename)
		}
		return out
	})
	set("open", func(path string) {
		e.rememberPos()
		if err := e.OpenFile(expandHome(path)); err != nil {
			s.throw("%v", err)
		}
	})
	set("save", func() bool { needWin(); return e.saveBuffer(e.Buf(), false) })
	set("readFile", func(path string) string {
		d, err := os.ReadFile(expandHome(path))
		if err != nil {
			s.throw("%v", err)
		}
		return string(d)
	})
	set("writeFile", func(path, text string) {
		if err := os.WriteFile(expandHome(path), []byte(text), 0o644); err != nil {
			s.throw("%v", err)
		}
	})
	set("shell", func(cmd string, input goja.Value) string {
		c := exec.Command("sh", "-c", cmd)
		if input != nil && !goja.IsUndefined(input) && !goja.IsNull(input) {
			c.Stdin = strings.NewReader(input.String())
		}
		out, err := c.CombinedOutput()
		if err != nil && len(out) == 0 {
			s.throw("%v", err)
		}
		return string(out)
	})

	// --- blocks & scrap
	set("block", func() goja.Value {
		text, t, ok := e.blockText()
		if !ok {
			return goja.Null()
		}
		st, en, _ := e.normBlock(e.Block.Buf)
		return rt.ToValue(map[string]any{
			"type": t.String(), "text": text, "file": e.Block.Buf.Filename,
			"start": map[string]any{"line": st.Line + 1, "col": st.Col + 1},
			"end":   map[string]any{"line": en.Line + 1, "col": en.Col + 1},
		})
	})
	set("markBlock", func(typ string, l1, c1, l2, c2 int) {
		needWin()
		t := map[string]BlockType{"char": BlockChar, "line": BlockLine, "column": BlockColumn}[strings.ToLower(typ)]
		if t == BlockNone {
			s.throw("block type must be char, line or column")
		}
		e.Block = Block{Type: t, Buf: e.Buf(), Start: Pos{l1 - 1, c1 - 1}, End: Pos{l2 - 1, c2 - 1}}
	})
	set("unmarkBlock", func() { e.Block = Block{} })
	set("replaceBlock", func(v goja.Value) {
		if fn, ok := goja.AssertFunction(v); ok {
			e.transformBlock(func(t string) string {
				r, err := fn(goja.Undefined(), rt.ToValue(t))
				if err != nil {
					panic(err)
				}
				return r.String()
			})
			return
		}
		txt := v.String()
		e.transformBlock(func(string) string { return txt })
	})
	set("scrap", func() string { return e.Scrap })
	set("setScrap", func(text string) { e.Scrap, e.ScrapType = text, BlockChar })

	// --- options & theme
	set("option", func(call goja.FunctionCall) goja.Value {
		name := strings.ToLower(call.Argument(0).String())
		ptrB := map[string]*bool{"insert": &e.Opt.Insert, "autoindent": &e.Opt.AutoIndent, "wordwrap": &e.Opt.WordWrap,
			"expandtabs": &e.Opt.ExpandTabs, "showeof": &e.Opt.ShowEOF, "backups": &e.Opt.Backups, "escmenu": &e.Opt.EscMenu, "linenumbers": &e.Opt.LineNumbers, "mouse": &e.Opt.Mouse}
		ptrI := map[string]*int{"rightmargin": &e.Opt.RightMargin, "leftmargin": &e.Opt.LeftMargin, "tabwidth": &e.Opt.TabWidth, "scripttimeout": &e.Opt.ScriptTimeout}
		set := len(call.Arguments) > 1
		if p, ok := ptrB[name]; ok {
			if set {
				*p = call.Argument(1).ToBoolean()
				if name == "mouse" {
					e.applyMouse()
				}
			}
			return rt.ToValue(*p)
		}
		if p, ok := ptrI[name]; ok {
			if set {
				*p = int(call.Argument(1).ToInteger())
				if *p < 1 && name == "tabwidth" {
					*p = 8
				}
			}
			return rt.ToValue(*p)
		}
		if name == "printcommand" {
			if set {
				e.Opt.PrintDevice = call.Argument(1).String()
			}
			return rt.ToValue(e.Opt.PrintDevice)
		}
		s.throw("unknown option %q", name)
		return nil
	})
	set("setColor", func(call goja.FunctionCall) goja.Value {
		bold := len(call.Arguments) > 3 && call.Argument(3).ToBoolean()
		if err := e.Theme.SetColor(call.Argument(0).String(), call.Argument(1).String(), call.Argument(2).String(), bold); err != nil {
			s.throw("%v", err)
		}
		return goja.Undefined()
	})
	set("themeElements", func() []string { return ThemeElements() })

	// --- about the editor
	set("version", func() map[string]any {
		bi := GetBuildInfo()
		return map[string]any{
			"version": Version, "name": ReleaseName(), "date": ReleaseDate(),
			"commit": bi.Commit, "built": bi.BuildDate, "go": bi.GoVersion, "platform": bi.Platform,
		}
	})

	rt.Set("editor", ed)

	con := rt.NewObject()
	con.Set("log", printf)
	con.Set("info", printf)
	con.Set("warn", printf)
	con.Set("error", printf)
	rt.Set("print", printf)
	rt.Set("console", con)
	rt.Set("load", func(path string) {
		p := expandHome(path)
		if !filepath.IsAbs(p) {
			p = filepath.Join(ConfigDir(), p)
		}
		if err := s.RunFile(p); err != nil {
			s.throw("%v", err)
		}
	})
}

const sampleInit = `// KooperEdit startup script (JavaScript).
// Lines and columns in the editor API are 1-based, like the status line.
// Reload with Macro > Reload scripts.

// Options
// editor.option("tabWidth", 4);
// editor.option("rightMargin", 78);

// Colors: editor.setColor(element, fg, bg, bold)
// Elements: see editor.themeElements(). Default is classic QEdit:
// editor.setColor("text", "white", "blue");
// editor.setColor("linenumber", "lightcyan", "blue");
// editor.option("lineNumbers", false);  // hide line numbers
// editor.setColor("block", "white", "green", true);

// Bind a key to a built-in command:
// editor.bindKey("Ctrl-K Z", "ZoomWindow");

// Bind a key to a JavaScript function: insert a timestamp
editor.bindKey("Alt-T", function () {
  editor.insert(new Date().toISOString());
});

// Add a command and a menu item: sort block or whole file, unique lines
editor.addCommand("UniqueLines", "Remove duplicate adjacent lines", function () {
  var out = [], prev = null;
  editor.text().split("\n").forEach(function (l) {
    if (l !== prev) out.push(l);
    prev = l;
  });
  editor.setText(out.join("\n"));
});
editor.addMenuItem("Macro", "Remove duplicate lines", "UniqueLines");

// Pipe the block (or the cursor line) through a shell command
editor.addCommand("FilterBlock", "Pipe block through a shell command", function () {
  var cmd = editor.prompt("Filter through:", "sort");
  if (cmd === null) return;
  if (!editor.block()) editor.exec("MarkLine");
  editor.replaceBlock(function (t) { return editor.shell(cmd, t).replace(/\n$/, ""); });
});
editor.addMenuItem("Block", "Filter block...", "FilterBlock");

// Hooks
// editor.on("save", function (name) { editor.message("saved " + name); });
`
