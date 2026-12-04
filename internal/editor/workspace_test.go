// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package editor

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

func wsEditor(t *testing.T, doc, script string) (*Editor, tcell.SimulationScreen) {
	t.Helper()
	e, s := newTestEditor(t, doc)
	e.Exec("ScriptWorkspace")
	if !e.ws.active {
		t.Fatal("workspace did not open")
	}
	setScript(e, script)
	return e, s
}

func setScript(e *Editor, src string) {
	b := e.ws.script.Buf
	b.SetText(src)
}

func output(e *Editor) string { return strings.TrimSuffix(e.ws.outBuf.Text(), "\n") }

func TestWorkspaceLayout(t *testing.T) {
	e, s := wsEditor(t, "doc line\n", "")
	if len(e.Windows) != 3 || e.win != 1 {
		t.Fatalf("windows=%d active=%d", len(e.Windows), e.win)
	}
	tw, sw, ow := e.Windows[0], e.Windows[1], e.Windows[2]
	if tw.X != 0 || tw.Wd != 40 || sw.X != 41 || ow.X != 41 || sw.Y != 0 || ow.Y != sw.H || tw.H != 25 {
		t.Fatalf("layout t=%+v s=%+v o=%+v", tw, sw, ow)
	}
	if !strings.HasSuffix(e.ws.script.Buf.Filename, "transforms/scratch.js") {
		t.Fatalf("script file %q", e.ws.script.Buf.Filename)
	}
	e.drawAll()
	cells, w, _ := s.GetContents()
	if r := cells[5*w+40].Runes; len(r) == 0 || r[0] != '│' {
		t.Fatal("missing divider")
	}
	// Document text appears in the left pane after the gutter.
	var row strings.Builder
	for x := 0; x < 20; x++ {
		row.WriteRune(cells[1*w+x].Runes[0])
	}
	if !strings.HasPrefix(row.String(), "  1 doc line") {
		t.Fatalf("left pane %q", row.String())
	}
	// Mouse click in the output pane activates it.
	e.HandleMouse(tcell.NewEventMouse(50, ow.Y+1, tcell.Button1, 0))
	e.HandleMouse(tcell.NewEventMouse(50, ow.Y+1, tcell.ButtonNone, 0))
	if e.win != 2 {
		t.Fatalf("click output -> win %d", e.win)
	}
	// Close restores a single window showing the document.
	keys(e, "Alt-Y")
	if e.ws.active || len(e.Windows) != 1 || e.Buf().Filename != tw.Buf.Filename || e.Win().Wd != 80 {
		t.Fatalf("exit: active=%v windows=%d", e.ws.active, len(e.Windows))
	}
}

func TestWorkspaceRunAndUndo(t *testing.T) {
	e, _ := wsEditor(t, "alpha\nbeta\n", `
const ls = editor.lines();
editor.setLines(ls.map(l => l.toUpperCase()));
editor.goto(1);
editor.insert(">> ");
print("count", ls.length, {a: 1});
console.log("done");
`)
	keys(e, "F5")
	doc := e.ws.target.Buf
	if got := strings.TrimSuffix(doc.Text(), "\n"); got != ">> ALPHA\nBETA" {
		t.Fatalf("doc %q", got)
	}
	out := output(e)
	for _, want := range []string{`count 2 {"a":1}`, "done", "✓ Done", "document changed"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	if e.win != 1 {
		t.Fatal("focus should return to the script pane")
	}
	// One undo in the document reverts the whole run.
	e.win = 0
	e.Exec("Undo")
	if got := strings.TrimSuffix(doc.Text(), "\n"); got != "alpha\nbeta" {
		t.Fatalf("after undo %q", got)
	}
}

func TestWorkspaceErrorJumpsToLine(t *testing.T) {
	e, _ := wsEditor(t, "x\n", "const a = 1;\n\nnoSuchFunction();\n")
	e.Exec("WorkspaceRun")
	out := output(e)
	if !strings.Contains(out, "✗") || !strings.Contains(out, "noSuchFunction") {
		t.Fatalf("output:\n%s", out)
	}
	if c := e.ws.script.Cursor; c.Line != 2 {
		t.Fatalf("cursor should be on the error line, got %+v", c)
	}
}

func TestWorkspaceTimeout(t *testing.T) {
	e, _ := wsEditor(t, "x\n", "for(;;){}")
	e.Opt.ScriptTimeout = 1
	start := time.Now()
	e.Exec("WorkspaceRun")
	if time.Since(start) > 5*time.Second {
		t.Fatal("timeout did not fire")
	}
	if !strings.Contains(output(e), "infinite loop") {
		t.Fatalf("output:\n%s", output(e))
	}
	// The runtime still works afterwards.
	setScript(e, "print('again')")
	e.Exec("WorkspaceRun")
	if !strings.Contains(output(e), "again") {
		t.Fatalf("after timeout:\n%s", output(e))
	}
}

func TestOutputIsReadOnly(t *testing.T) {
	e, _ := wsEditor(t, "x\n", "print('hello')")
	e.Exec("WorkspaceRun")
	before := output(e)
	e.win = 2
	keys(e, "text:zzz", "Enter", "Ctrl-Y")
	if output(e) != before {
		t.Fatalf("output was edited:\n%s", output(e))
	}
}

func TestNewDocumentFromScript(t *testing.T) {
	e, _ := wsEditor(t, "a,b\n1,2\n", `editor.newDocument("converted", "out.json")`)
	e.Exec("WorkspaceRun")
	tb := e.ws.target.Buf
	if strings.TrimSpace(tb.Text()) != "converted" || !strings.HasSuffix(tb.Filename, "out.json") || !tb.Modified {
		t.Fatalf("target now %q %q", tb.Filename, tb.Text())
	}
	if len(e.Buffers) < 3 {
		t.Fatal("original document should stay loaded")
	}
}

func TestWorkspaceExamplesRun(t *testing.T) {
	inputs := map[string]string{
		"Tidy":         "a  \n\tb\n\n\n\nc\n\n",
		"CSV -> JSON":  "name,age,note\nAnn,31,\"likes, commas\"\nBob,4,\"say \"\"hi\"\"\"\n",
		"JSON -> CSV":  `[{"a":1,"b":"x,y"},{"a":2,"c":true}]`,
		"CSV -> Mark":  "h1,h2\nv1,v2\n",
		"Pretty-print": `{"a":[1,2],"b":{"c":null}}`,
		"Sort lines":   "b\na\nB\na\n",
		"Search and":   "12/03/2024 “quoted”  \n",
		"Extract":      "mail bob@example.com and ann@test.org\nbob@example.com\n",
		"key=value":    "# c\nname = x\n[db]\nhost: \"localhost\"\n",
		"Lines -> SQL": "Ann,ann@x.com\nO'Neil,o@x.com\n",
		"Number":       "a\nb\n",
		"Statistics":   "the cat the dog\n",
	}
	for _, ex := range workspaceExamples {
		var in string
		for k, v := range inputs {
			if strings.HasPrefix(ex.name, k) {
				in = v
			}
		}
		if in == "" {
			t.Errorf("no test input for example %q", ex.name)
			continue
		}
		t.Run(ex.name, func(t *testing.T) {
			e, s := wsEditor(t, in, ex.code)
			if strings.HasPrefix(ex.name, "Lines -> SQL") {
				s.InjectKey(tcell.KeyEnter, 0, 0) // accept default table name
			}
			e.Exec("WorkspaceRun")
			out := output(e)
			if strings.Contains(out, "✗") || !strings.Contains(out, "✓ Done") {
				t.Fatalf("output:\n%s", out)
			}
			doc := strings.TrimSuffix(e.ws.target.Buf.Text(), "\n")
			switch {
			case strings.HasPrefix(ex.name, "Tidy"):
				if doc != "a\n        b\n\nc" {
					t.Errorf("tidy: %q", doc)
				}
			case strings.HasPrefix(ex.name, "CSV -> JSON"):
				var v []map[string]any
				if err := json.Unmarshal([]byte(doc), &v); err != nil || len(v) != 2 || v[0]["note"] != "likes, commas" || v[0]["age"] != float64(31) || v[1]["note"] != `say "hi"` {
					t.Errorf("csv->json: %v %s", err, doc)
				}
			case strings.HasPrefix(ex.name, "JSON -> CSV"):
				if doc != "a,b,c\n1,\"x,y\",\n2,,true" {
					t.Errorf("json->csv: %q", doc)
				}
			case strings.HasPrefix(ex.name, "Sort lines"):
				if doc != "a\nb\nB" {
					t.Errorf("sort: %q", doc)
				}
			case strings.HasPrefix(ex.name, "Search and"):
				if doc != "2024-03-12 \"quoted\"" {
					t.Errorf("regex: %q", doc)
				}
			case strings.HasPrefix(ex.name, "Lines -> SQL"):
				if !strings.Contains(doc, "INSERT INTO people (name, email) VALUES ('O''Neil', 'o@x.com');") {
					t.Errorf("sql: %q", doc)
				}
			case strings.HasPrefix(ex.name, "key=value"):
				if !strings.Contains(doc, `"host": "localhost"`) {
					t.Errorf("ini: %q", doc)
				}
			}
		})
	}
}

func TestWorkspaceKey(t *testing.T) {
	e, _ := newTestEditor(t, "x\n")
	keys(e, "Alt-Y")
	if !e.ws.active {
		t.Fatal("Alt-Y should open the workspace (QEdit layout)")
	}
	keys(e, "Alt-Y")
	if e.ws.active {
		t.Fatal("Alt-Y should close the workspace")
	}
	e.SetKeymap(KeymapVSCode)
	keys(e, "Alt-Y")
	if !e.ws.active {
		t.Fatal("Alt-Y should open the workspace (VS Code layout)")
	}
	// Ctrl+Tab combinations are left alone (ChromeOS uses them for tabs).
	e2, _ := newTestEditor(t, "x\n")
	e2.HandleKey(tcell.NewEventKey(tcell.KeyBacktab, 0, tcell.ModCtrl))
	if e2.ws.active {
		t.Fatal("Ctrl-Shift-Tab should not be bound")
	}
}

// docs/commands.md is generated; fail if someone changed keys or commands
// without running `make docs`.
func TestCommandReferenceUpToDate(t *testing.T) {
	data, err := os.ReadFile("../../docs/commands.md")
	if err != nil {
		t.Skip("docs/commands.md not present")
	}
	if string(data) != CommandReference() {
		t.Fatal("docs/commands.md is out of date: run `make docs`")
	}
}

func TestRunTwiceAndDocSnippets(t *testing.T) {
	e, s := wsEditor(t, "a \nb\n", "const lines = editor.lines();\nprint(lines.length, /x/g);\nlines.length")
	e.Exec("WorkspaceRun")
	e.Exec("WorkspaceRun")
	out := output(e)
	if strings.Contains(out, "✗") || !strings.Contains(out, "2 /x/g") || !strings.Contains(out, "⇒ 2") {
		t.Fatalf("second run:\n%s", out)
	}
	// Snippets from docs/script-workspace.md.
	snippets := map[string][2]string{
		"csv": {"name,age\nAnn,31\nBob,\n", `
const [header, ...rows] = editor.lines().filter(l => l.trim()).map(l => l.split(","));
const data = rows.map(r => Object.fromEntries(header.map((h, i) => [h.trim(), r[i]?.trim() ?? ""])));
editor.newDocument(JSON.stringify(data, null, 2), "data.json");
print(data.length, "records");`},
		"fixed": {"Widget              5       1.50\n---\n", `
const out = ["name,qty,price"];
for (const l of editor.lines()) {
  if (!l.trim() || l.startsWith("---")) continue;
  const name = l.slice(0, 20).trim(), qty = l.slice(20, 28).trim(), price = l.slice(28).trim();
  out.push([name, qty, price].map(v => /[",]/.test(v) ? ` + "`\"${v.replace(/\"/g, '\"\"')}\"`" + ` : v).join(","));
}
editor.newDocument(out.join("\n"), "report.csv");`},
		"counts": {"x ERROR y\nINFO\nERROR\n", `
const counts = {};
for (const l of editor.lines()) {
  const m = l.match(/\b(ERROR|WARN|INFO)\b/);
  if (m) counts[m[1]] = (counts[m[1]] || 0) + 1;
}
print(counts);`},
		"named": {"2024-01-02\n", `
const m = editor.line(1).match(/(?<y>\d+)-(?<m>\d+)/);
print(m.groups.y, [..."ab"].length, ` + "`t${1+1}`" + `);
class A { get v() { return 1 } }
print(new A().v, new Map([[1,2]]).size);`},
	}
	for name, sn := range snippets {
		e.ws.target.Buf.SetText(sn[0])
		setScript(e, sn[1])
		e.Exec("WorkspaceRun")
		out := output(e)
		if strings.Contains(out, "✗") {
			t.Errorf("%s:\n%s", name, out)
		}
		switch name {
		case "csv":
			if !strings.Contains(e.ws.target.Buf.Text(), `"age": ""`) {
				t.Errorf("csv result %q", e.ws.target.Buf.Text())
			}
		case "fixed":
			if !strings.Contains(e.ws.target.Buf.Text(), "Widget,5,1.50") {
				t.Errorf("fixed result %q", e.ws.target.Buf.Text())
			}
		case "counts":
			if !strings.Contains(out, `{"ERROR":2,"INFO":1}`) {
				t.Errorf("counts:\n%s", out)
			}
		case "named":
			if !strings.Contains(out, "2024 2 t2") || !strings.Contains(out, "1 1") {
				t.Errorf("named:\n%s", out)
			}
		}
	}
	_ = s
}
