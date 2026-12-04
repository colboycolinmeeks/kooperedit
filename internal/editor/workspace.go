// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package editor

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/dop251/goja"
)

// The script workspace is a three pane layout for writing JavaScript that
// transforms a document:
//
//	┌──────────────┬──────────────┐
//	│              │  script (JS) │
//	│   document   │              │
//	│   (target)   ├──────────────┤
//	│              │    output    │
//	└──────────────┴──────────────┘
//
// F5 runs the script with the document as the current buffer, so the whole
// editor API works on it, and every change the run makes is a single undo
// step in the document.

type workspace struct {
	active   bool
	target   *Window
	script   *Window
	output   *Window
	saved    []*Window
	savedWin int

	outBuf    *Buffer
	scriptBuf *Buffer
	lastTgt   *Buffer
}

const minWorkspaceWidth = 40

// wsKeys override the keymap while the workspace is open.
var wsKeys = map[string]string{
	"F5":       "WorkspaceRun",
	"F6":       "NextWindow",
	"Shift-F6": "PrevWindow",
}

func (e *Editor) registerWorkspaceCommands() {
	e.addCmd("ScriptWorkspace", "Open/close the script workspace (document | script | output)", func(e *Editor) {
		if e.ws.active {
			e.exitWorkspace()
		} else {
			e.enterWorkspace()
		}
	})
	e.addCmd("WorkspaceRun", "Run the workspace script against the document", func(e *Editor) {
		if !e.ws.active {
			e.Error("Open the script workspace first (Script menu or Alt-Y)")
			return
		}
		e.runWorkspace()
	})
	e.addCmd("WorkspaceClearOutput", "Clear the output pane", func(e *Editor) { e.clearOutput() })
	e.addCmd("WorkspaceNewScript", "Start a new workspace script", func(e *Editor) {
		name, ok := e.Prompt("New script file:", filepath.Join(transformsDir(), "transform.js"), "script")
		if !ok || name == "" {
			return
		}
		name = expandHome(name)
		if _, err := os.Stat(name); err == nil {
			if e.YesNo(filepath.Base(name)+" exists. Open it instead") != 'Y' {
				return
			}
		} else if err := writeTemplate(name); err != nil {
			e.Error("%v", err)
			return
		}
		e.loadWorkspaceScript(name)
	})
	e.addCmd("WorkspaceOpenScript", "Open a script in the workspace", func(e *Editor) {
		names := e.promptFile("Script to open (Enter to browse):")
		if len(names) == 0 {
			return
		}
		if p := e.resolveSpec(names[0]); p != "" {
			e.loadWorkspaceScript(p)
		}
	})
	e.addCmd("WorkspaceSaveScript", "Save the workspace script", func(e *Editor) {
		if e.ws.scriptBuf == nil || e.bufIndex(e.ws.scriptBuf) < 0 {
			e.Error("No workspace script")
			return
		}
		e.saveBuffer(e.ws.scriptBuf, false)
	})
	e.addCmd("WorkspaceExamples", "Load an example transform script", cmdWorkspaceExamples)
}

func transformsDir() string { return ConfigPath("transforms") }

func writeTemplate(name string) error {
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		return err
	}
	return os.WriteFile(name, []byte(workspaceTemplate), 0o644)
}

func (e *Editor) outputBuffer() *Buffer {
	if e.ws.outBuf == nil {
		b := NewBuffer("")
		b.Title = "[Output]"
		b.ReadOnly = true
		e.ws.outBuf = b
	}
	return e.ws.outBuf
}

func (e *Editor) enterWorkspace() {
	if len(e.Windows) == 0 {
		return
	}
	if e.W < minWorkspaceWidth {
		e.Error("The screen is too narrow for the script workspace")
		return
	}
	target := e.Buf()
	if target == e.ws.scriptBuf || target == e.ws.outBuf {
		if e.ws.lastTgt != nil && e.bufIndex(e.ws.lastTgt) >= 0 {
			target = e.ws.lastTgt
		}
	}
	// Script buffer: the last one used, else the scratch script.
	sb := e.ws.scriptBuf
	if sb == nil || e.bufIndex(sb) < 0 {
		p := filepath.Join(transformsDir(), "scratch.js")
		if _, err := os.Stat(p); os.IsNotExist(err) {
			if err := writeTemplate(p); err != nil {
				e.Error("%v", err)
				return
			}
		}
		b, err := e.loadBuffer(p)
		if err != nil {
			e.Error("%v", err)
			return
		}
		sb = b
	}
	e.rememberPos()
	w := e.Win()
	tw := &Window{Buf: target, Cursor: w.Cursor, Top: w.Top, Left: w.Left, desiredVis: -1}
	if target != w.Buf {
		tw.Cursor, tw.Top, tw.Left = Pos{}, 0, 0
		if p, ok := bufPositions[target]; ok {
			tw.Cursor, tw.Top = p.pos, p.top
		}
	}
	sw := &Window{Buf: sb, desiredVis: -1}
	if p, ok := bufPositions[sb]; ok {
		sw.Cursor, sw.Top = p.pos, p.top
	}
	ow := &Window{Buf: e.outputBuffer(), desiredVis: -1}
	e.ws = workspace{active: true, target: tw, script: sw, output: ow,
		saved: e.Windows, savedWin: e.win, outBuf: e.ws.outBuf, scriptBuf: sb, lastTgt: target}
	for _, o := range e.ws.saved {
		o.zoomed = false
	}
	e.Windows = []*Window{tw, sw, ow}
	e.win = 1
	e.layout()
	if e.ws.outBuf.LineCount() <= 1 && len(e.ws.outBuf.Line(0)) == 0 {
		e.appendOutput("Script workspace: the script (top right) runs against the document (left).\n" +
			"F5 run · F6 next pane · Script > Examples · Alt-Y or Script > Workspace to close")
	}
	e.Message("Script workspace — F5 runs the script against %s", filepath.Base(displayName(target)))
}

func (e *Editor) exitWorkspace() {
	ws := &e.ws
	if !ws.active {
		return
	}
	for _, w := range e.Windows {
		bufPositions[w.Buf] = savedBufPos{w.Cursor, w.Top}
	}
	tgt := ws.target
	ws.active = false
	e.Windows = ws.saved
	e.win = ws.savedWin
	// Drop windows whose buffers were closed in the meantime.
	for _, w := range e.Windows {
		if e.bufIndex(w.Buf) < 0 && len(e.Buffers) > 0 {
			w.Buf = e.Buffers[0]
			w.Cursor, w.Top, w.Left = Pos{}, 0, 0
		}
	}
	if e.win >= len(e.Windows) {
		e.win = 0
	}
	// The window we came from shows the document as it is now.
	if aw := e.Win(); tgt != nil && e.bufIndex(tgt.Buf) >= 0 {
		aw.Buf, aw.Cursor, aw.Top, aw.Left = tgt.Buf, tgt.Cursor, tgt.Top, tgt.Left
		ws.lastTgt = tgt.Buf
	}
	ws.target, ws.script, ws.output, ws.saved = nil, nil, nil, nil
	e.layout()
	e.ensureVisible()
}

// loadBuffer loads a file into the ring without showing it.
func (e *Editor) loadBuffer(name string) (*Buffer, error) {
	abs, _ := filepath.Abs(name)
	for _, b := range e.Buffers {
		if b.Filename == abs {
			return b, nil
		}
	}
	b, _, err := LoadBuffer(name)
	if err != nil {
		return nil, err
	}
	e.Buffers = append(e.Buffers, b)
	return b, nil
}

func (e *Editor) loadWorkspaceScript(name string) {
	b, err := e.loadBuffer(name)
	if err != nil {
		e.Error("%v", err)
		return
	}
	e.ws.scriptBuf = b
	if !e.ws.active {
		e.enterWorkspace()
		return
	}
	sw := e.ws.script
	bufPositions[sw.Buf] = savedBufPos{sw.Cursor, sw.Top}
	sw.Buf, sw.Cursor, sw.Top, sw.Left = b, Pos{}, 0, 0
	if p, ok := bufPositions[b]; ok {
		sw.Cursor, sw.Top = p.pos, p.top
	}
	e.win = 1
}

// layoutWorkspace positions the three panes. Returns false if the
// workspace windows are not the current ones.
func (e *Editor) layoutWorkspace() bool {
	ws := &e.ws
	if len(e.Windows) != 3 || e.Windows[0] != ws.target || e.Windows[1] != ws.script || e.Windows[2] != ws.output {
		return false
	}
	left := e.W / 2
	right := e.W - left - 1 // one column for the divider
	top := max(3, e.H*2/3)
	ws.target.X, ws.target.Wd, ws.target.Y, ws.target.H = 0, left, 0, e.H
	ws.script.X, ws.script.Wd, ws.script.Y, ws.script.H = left+1, right, 0, top
	ws.output.X, ws.output.Wd, ws.output.Y, ws.output.H = left+1, right, top, e.H-top
	return true
}

func (e *Editor) drawWorkspaceFrame() {
	ws := &e.ws
	if !ws.active || ws.target == nil || ws.target.zoomed || ws.script.zoomed || ws.output.zoomed {
		return
	}
	x := ws.target.X + ws.target.Wd
	if x >= e.W {
		return
	}
	for y := 0; y < e.H; y++ {
		e.screen.SetContent(x, y, '│', nil, e.Theme.Box)
	}
}

// wsLabel tags the status lines of the workspace panes.
func (e *Editor) wsLabel(w *Window) string {
	ws := &e.ws
	if !ws.active {
		return ""
	}
	switch w {
	case ws.target:
		return "[DOCUMENT]"
	case ws.script:
		return "[SCRIPT · F5 run]"
	}
	return ""
}

func displayName(b *Buffer) string {
	if b.Filename != "" {
		return b.Filename
	}
	if b.Title != "" {
		return b.Title
	}
	return "[unnamed]"
}

// ---------------------------------------------------------------- output

func (e *Editor) appendOutput(text string) {
	b := e.outputBuffer()
	b.internal = true
	last := b.LineCount() - 1
	if b.LineCount() == 1 && len(b.Line(0)) == 0 {
		b.Insert(Pos{0, 0}, text)
	} else {
		b.Insert(Pos{last, len(b.Line(last))}, "\n"+text)
	}
	b.internal = false
	b.Modified = false
	// Keep the output scrolled to the end.
	for _, w := range e.Windows {
		if w.Buf == b {
			n := b.LineCount() - 1
			w.Cursor = Pos{n, 0}
			w.Top = max(0, n-w.textRows()+1)
		}
	}
}

func (e *Editor) clearOutput() {
	b := e.outputBuffer()
	b.internal = true
	b.SetText("")
	b.internal = false
	for _, w := range e.Windows {
		if w.Buf == b {
			w.Cursor, w.Top, w.Left = Pos{}, 0, 0
		}
	}
}

// Print writes to the output pane in the workspace, else the status line.
func (e *Editor) Print(s string) {
	if e.ws.active {
		e.appendOutput(s)
		return
	}
	e.Message("%s", strings.ReplaceAll(s, "\n", " ⏎ "))
}

// ---------------------------------------------------------------- running

var jsPosRe = regexp.MustCompile(`:(\d+):(\d+)`)

func (e *Editor) runWorkspace() {
	ws := &e.ws
	if e.script == nil {
		e.Error("Scripting is not available")
		return
	}
	sb, tgt := ws.script.Buf, ws.target
	src := sb.Text()
	name := filepath.Base(displayName(sb))
	e.clearOutput()
	e.appendOutput(fmt.Sprintf("── %s ▶ %s  %s ──", name, filepath.Base(displayName(tgt.Buf)), time.Now().Format("15:04:05")))

	prevWin := e.win
	e.win = 0 // the document is the current buffer while the script runs
	tb := tgt.Buf
	origBuf := tb
	undoBefore := len(tb.undo)
	tb.BeginGroup("", tgt.Cursor)
	start := time.Now()
	v, err := e.script.guard(func() (goja.Value, error) {
		// Wrapping the script in a block gives each run its own scope for
		// const/let (so it can be run again) while keeping line numbers and
		// the value of the last statement.
		return e.script.rt.RunScript(name, "{"+src+"\n}")
	})
	elapsed := time.Since(start)
	if e.ws.active && len(e.Windows) == 3 {
		tb = e.Windows[0].Buf
	}
	tb.EndGroup(e.Windows[0].Cursor)
	if !e.ws.active { // the script closed the workspace
		return
	}
	e.win = prevWin
	if e.win >= len(e.Windows) {
		e.win = 1
	}
	changed := tb == origBuf && len(tb.undo) > undoBefore
	if err != nil {
		msg := trimJSErr(err)
		e.appendOutput("✗ " + msg)
		// Jump to the error position in the script.
		if m := jsPosRe.FindStringSubmatch(msg); m != nil && strings.Contains(msg, name) {
			ln, _ := strconv.Atoi(m[1])
			col, _ := strconv.Atoi(m[2])
			sw := ws.script
			if ln >= 1 && ln <= sw.Buf.LineCount() {
				sw.Cursor = Pos{ln - 1, max(0, col-1)}
				sw.desiredVis = -1
			}
		}
		if changed {
			e.appendOutput("  (changes made before the error are one undo step in the document)")
		}
		e.Error("Script error — see output")
		return
	}
	if v != nil && !goja.IsUndefined(v) && !goja.IsNull(v) {
		e.appendOutput("⇒ " + v.String())
	}
	status := "document unchanged"
	if changed {
		status = "document changed — undo in the document reverts the whole run"
	}
	if tgt.Buf != origBuf {
		status = "result is in " + filepath.Base(displayName(tgt.Buf)) + " (the original is still open: Alt-N/Ctrl-PgDn)"
	}
	e.appendOutput(fmt.Sprintf("✓ Done in %s — %s", elapsed.Round(time.Millisecond), status))
	e.Message("Script finished in %s", elapsed.Round(time.Millisecond))
}

// ---------------------------------------------------------------- examples

func cmdWorkspaceExamples(e *Editor) {
	names := make([]string, len(workspaceExamples))
	for i, x := range workspaceExamples {
		names[i] = x.name
	}
	i := e.Pick("Example Scripts", names, 0)
	if i < 0 {
		return
	}
	if !e.ws.active {
		e.enterWorkspace()
		if !e.ws.active {
			return
		}
	}
	sw := e.ws.script
	e.win = 1
	b := sw.Buf
	e.edit("", func() {
		last := b.LineCount() - 1
		b.Delete(Pos{0, 0}, Pos{last, len(b.Line(last))})
		b.Insert(Pos{0, 0}, strings.TrimLeft(workspaceExamples[i].code, "\n"))
	})
	sw.Cursor, sw.Top = Pos{}, 0
	e.Message("Loaded example %q — F5 to run, Ctrl-Z/Alt-Backspace in the script to get yours back", workspaceExamples[i].name)
}

const workspaceTemplate = `// Script workspace: this script runs against the document on the left.
//
//   F5         run the script
//   F6         move between panes (or click with the mouse)
//   Script menu: examples, new/open/save script, close the workspace
//
// All changes a run makes are ONE undo step in the document, so undo there
// (Ctrl-Z with VS Code keys, Alt-Backspace with QEdit keys) reverts the run.
// print(...) and console.log(...) write to the output pane below.
// The full API is described in docs/scripting.md.

const lines = editor.lines();
print("The document has " + lines.length + " lines.");

// Try it: remove trailing spaces from every line, then press F5.
// editor.setLines(lines.map(l => l.replace(/\s+$/, "")));
`

type example struct{ name, code string }

var workspaceExamples = []example{
	{"Tidy whitespace (trailing spaces, tabs, blank lines)", `
// Tidy whitespace:
//  - remove trailing spaces and tabs
//  - expand tabs to spaces
//  - collapse runs of blank lines to one
//  - remove blank lines at the end
const tab = " ".repeat(editor.option("tabWidth"));
let out = [];
for (const raw of editor.lines()) {
  const line = raw.replace(/\t/g, tab).replace(/\s+$/, "");
  if (line === "" && out.length && out[out.length - 1] === "") continue;
  out.push(line);
}
while (out.length > 1 && out[out.length - 1] === "") out.pop();
editor.setLines(out);
print("Tidied " + out.length + " lines");
`},
	{"CSV -> JSON (first row is the header)", `
// Convert CSV (with a header row) to a JSON array of objects.
// Handles quoted fields, doubled quotes and commas inside quotes.
function parseCSV(text, sep = ",") {
  const rows = [];
  let row = [], field = "", q = false;
  for (let i = 0; i < text.length; i++) {
    const c = text[i];
    if (q) {
      if (c === '"' && text[i + 1] === '"') { field += '"'; i++; }
      else if (c === '"') q = false;
      else field += c;
    } else if (c === '"') q = true;
    else if (c === sep) { row.push(field); field = ""; }
    else if (c === "\n") { row.push(field); rows.push(row); row = []; field = ""; }
    else if (c !== "\r") field += c;
  }
  if (field !== "" || row.length) { row.push(field); rows.push(row); }
  return rows;
}

const rows = parseCSV(editor.text());
const header = rows.shift();
const data = rows.map(r => {
  const o = {};
  header.forEach((h, i) => {
    const v = r[i] === undefined ? "" : r[i];
    o[h] = v !== "" && !isNaN(v) ? Number(v) : v;   // numbers stay numbers
  });
  return o;
});
// Put the result in a new document so the CSV is kept:
editor.newDocument(JSON.stringify(data, null, 2), "output.json");
print("Converted " + data.length + " rows");
`},
	{"JSON -> CSV", `
// Convert a JSON array of objects into CSV.
const data = JSON.parse(editor.text());
if (!Array.isArray(data)) throw new Error("expected a JSON array");
const cols = [];
data.forEach(o => Object.keys(o).forEach(k => { if (!cols.includes(k)) cols.push(k); }));
const esc = v => {
  if (v === null || v === undefined) return "";
  const s = typeof v === "object" ? JSON.stringify(v) : String(v);
  return /[",\n]/.test(s) ? '"' + s.replace(/"/g, '""') + '"' : s;
};
const out = [cols.join(",")].concat(data.map(o => cols.map(c => esc(o[c])).join(",")));
editor.newDocument(out.join("\n"), "output.csv");
print(data.length + " rows, " + cols.length + " columns");
`},
	{"CSV -> Markdown table", `
// Turn simple CSV (no quoted commas) into a Markdown table.
const rows = editor.lines().filter(l => l.trim() !== "").map(l => l.split(",").map(s => s.trim()));
const widths = rows[0].map((_, i) => Math.max(...rows.map(r => (r[i] || "").length), 3));
const fmt = r => "| " + widths.map((w, i) => (r[i] || "").padEnd(w)).join(" | ") + " |";
const out = [fmt(rows[0]), "| " + widths.map(w => "-".repeat(w)).join(" | ") + " |"]
  .concat(rows.slice(1).map(fmt));
editor.setLines(out);
`},
	{"Pretty-print JSON", `
// Re-indent JSON with 2 spaces (use JSON.stringify(x) to minify instead).
editor.setText(JSON.stringify(JSON.parse(editor.text()), null, 2));
`},
	{"Sort lines and remove duplicates", `
// Sort lines case-insensitively and drop duplicates.
// If a block is marked, only its lines are processed.
const b = editor.block();
const sortUnique = text => {
  const seen = new Set();
  return text.split("\n")
    .sort((a, b) => a.toLowerCase().localeCompare(b.toLowerCase()))
    .filter(l => !seen.has(l) && seen.add(l))
    .join("\n");
};
if (b) editor.replaceBlock(t => sortUnique(t.replace(/\n$/, "")));
else editor.setText(sortUnique(editor.text()));
`},
	{"Search and replace with several regex rules", `
// Apply a list of regular-expression rules in order.
const rules = [
  [/\r/g, ""],                         // stray carriage returns
  [/[ \t]+$/gm, ""],                   // trailing whitespace
  [/“|”/g, '"'], [/‘|’/g, "'"],        // smart quotes -> plain
  [/(\d{2})\/(\d{2})\/(\d{4})/g, "$3-$2-$1"],  // dd/mm/yyyy -> yyyy-mm-dd
];
let text = editor.text();
for (const [re, rep] of rules) {
  const n = (text.match(re) || []).length;
  text = text.replace(re, rep);
  print(re + " -> " + n + " change(s)");
}
editor.setText(text);
`},
	{"Extract matches to the output pane", `
// List every e-mail address (change the pattern to suit).
const re = /[\w.+-]+@[\w-]+\.[\w.-]+/g;
const found = new Map();
editor.lines().forEach((l, i) => {
  for (const m of l.matchAll(re)) {
    if (!found.has(m[0])) found.set(m[0], i + 1);
  }
});
for (const [addr, line] of found) print(String(line).padStart(5) + ": " + addr);
print(found.size + " unique match(es) — document not changed");
`},
	{"key=value (.env / INI) -> JSON", `
// Convert "key = value" lines (with optional [sections]) to JSON.
const out = {};
let section = out;
for (const raw of editor.lines()) {
  const line = raw.trim();
  if (!line || line.startsWith("#") || line.startsWith(";")) continue;
  const sec = line.match(/^\[(.+)\]$/);
  if (sec) { section = out[sec[1]] = {}; continue; }
  const kv = line.match(/^([^=:]+)[=:](.*)$/);
  if (kv) section[kv[1].trim()] = kv[2].trim().replace(/^"(.*)"$/, "$1");
}
editor.newDocument(JSON.stringify(out, null, 2), "output.json");
`},
	{"Lines -> SQL INSERT statements", `
// Each "name,email" line becomes an INSERT statement.
const table = editor.prompt("Table name:", "people");
if (table === null) throw new Error("cancelled");
const q = s => "'" + s.trim().replace(/'/g, "''") + "'";
const out = editor.lines()
  .filter(l => l.trim() !== "")
  .map(l => "INSERT INTO " + table + " (name, email) VALUES (" + l.split(",").map(q).join(", ") + ");");
editor.setLines(out);
`},
	{"Number lines", `
// Prefix every line with its number.
const lines = editor.lines();
const w = String(lines.length).length;
editor.setLines(lines.map((l, i) => String(i + 1).padStart(w) + "  " + l));
`},
	{"Statistics (no changes)", `
// Report on the document without changing it.
const text = editor.text();
const lines = editor.lines();
const words = text.split(/\s+/).filter(Boolean);
const freq = {};
words.forEach(w => { w = w.toLowerCase().replace(/[^\w']/g, ""); if (w) freq[w] = (freq[w] || 0) + 1; });
print("Lines:      " + lines.length);
print("Words:      " + words.length);
print("Characters: " + text.length);
print("Longest line: " + Math.max(...lines.map(l => l.length)));
print("Top words:");
Object.entries(freq).sort((a, b) => b[1] - a[1]).slice(0, 10)
  .forEach(([w, n]) => print("  " + String(n).padStart(5) + "  " + w));
`},
}
