// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package editor

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

const sampleDoc = "The quick brown fox jumps over the lazy dog.\n" +
	"Order date: 03/11/2026, shipped 15/11/2026\n" +
	"user_name = first_name + last_name   \n" + // trailing spaces on purpose
	"the end\n" +
	"the end\n" +
	"alice,3\n" +
	"bob,10\n"

type docSample struct{ title, code string }

func scriptingSamples(t *testing.T) []docSample {
	t.Helper()
	data, err := os.ReadFile("../../SCRIPTING.md")
	if err != nil {
		t.Skip("SCRIPTING.md not present")
	}
	s := string(data)
	a := strings.Index(s, "## 5. Samples")
	b := strings.Index(s, "## More")
	if a < 0 || b < a {
		t.Fatal("samples section not found")
	}
	var out []docSample
	for _, part := range strings.Split(s[a:b], "\n### ")[1:] {
		title := strings.SplitN(part, "\n", 2)[0]
		i := strings.Index(part, "```js\n")
		j := strings.Index(part[i+6:], "```")
		if i < 0 || j < 0 {
			t.Fatalf("sample %q has no js block", title)
		}
		out = append(out, docSample{title, part[i+6 : i+6+j]})
	}
	if len(out) < 15 {
		t.Fatalf("only %d samples found", len(out))
	}
	return out
}

var (
	addCmdRe  = regexp.MustCompile(`addCommand\("(\w+)"`)
	bindKeyRe = regexp.MustCompile(`bindKey\("([^"]+)"`)
)

// TestScriptingSamples runs every sample in SCRIPTING.md: workspace scripts
// are run with F5 semantics, start-up snippets are evaluated and then each
// command/key they define is triggered.
func TestScriptingSamples(t *testing.T) {
	for _, smp := range scriptingSamples(t) {
		t.Run(smp.title, func(t *testing.T) {
			defines := addCmdRe.MatchString(smp.code) || bindKeyRe.MatchString(smp.code) ||
				strings.Contains(smp.code, "editor.on(")
			if !defines {
				// Workspace script.
				e, _ := wsEditor(t, sampleDoc, smp.code)
				e.Exec("WorkspaceRun")
				out := output(e)
				if strings.Contains(out, "✗") || !strings.Contains(out, "✓ Done") {
					t.Fatalf("run failed:\n%s", out)
				}
				checkWorkspaceSample(t, smp.title, e, out)
				return
			}
			// Start-up snippet: define, then trigger everything it defines.
			triggers := []string{}
			for _, m := range addCmdRe.FindAllStringSubmatch(smp.code, -1) {
				triggers = append(triggers, "cmd:"+m[1])
			}
			for _, m := range bindKeyRe.FindAllStringSubmatch(smp.code, -1) {
				triggers = append(triggers, "key:"+m[1])
			}
			if strings.Contains(smp.code, "editor.on(") {
				triggers = append(triggers, "hook")
			}
			for _, trig := range triggers {
				e, s := newTestEditor(t, sampleDoc)
				if _, err := e.script.Eval(smp.code); err != nil {
					t.Fatalf("eval: %v", err)
				}
				e.Block = Block{Type: BlockChar, Buf: e.Buf(), Start: Pos{0, 4}, End: Pos{0, 8}} // "quick"
				for i := 0; i < 3; i++ {
					s.InjectKey(tcell.KeyEnter, 0, 0) // accept prompt defaults / first pick
				}
				s.InjectKey(tcell.KeyEscape, 0, 0) // close any text window
				e.message, e.msgErr = "", false
				switch {
				case strings.HasPrefix(trig, "cmd:"):
					if !e.Exec(trig[4:]) {
						t.Fatalf("command %s not defined", trig[4:])
					}
				case strings.HasPrefix(trig, "key:"):
					keys(e, trig[4:])
				case trig == "hook":
					mk := t.TempDir() + "/Makefile"
					os.WriteFile(mk, []byte("all:\n"), 0o644)
					if err := e.OpenFile(mk); err != nil {
						t.Fatal(err)
					}
					if e.Opt.ExpandTabs || e.Opt.TabWidth != 8 {
						t.Fatalf("hook did not set Makefile options: %+v", e.Opt)
					}
				}
				if e.msgErr {
					t.Fatalf("%s: error %q", trig, e.message)
				}
				checkSnippet(t, trig, e)
			}
		})
	}
}

func checkWorkspaceSample(t *testing.T, title string, e *Editor, out string) {
	doc := strings.TrimSuffix(e.ws.target.Buf.Text(), "\n")
	want := func(cond bool, msg string) {
		if !cond {
			t.Errorf("%s\noutput:\n%s\ndocument:\n%s", msg, out, doc)
		}
	}
	switch {
	case strings.HasPrefix(title, "Search and replace (plain"):
		want(strings.Contains(doc, "brown cat jumps") && strings.Contains(out, "Replaced 1 occurrence"), "plain replace")
	case strings.HasPrefix(title, "Search and replace with a regular"):
		want(strings.Contains(doc, "2026-11-03, shipped 2026-11-15") && strings.Contains(out, "2 date(s)"), "regex dates")
	case strings.HasPrefix(title, "Regex replace with a function"):
		want(strings.Contains(doc, "userName = firstName + lastName"), "snake to camel")
	case strings.HasPrefix(title, "Document statistics"):
		want(strings.Contains(out, "Words:") && strings.Contains(out, "Most common:"), "stats")
	case strings.HasPrefix(title, "Find matching lines"):
		want(strings.HasSuffix(e.ws.target.Buf.Filename, "matches.txt") && strings.HasPrefix(doc, "1: The quick"), "grep")
	case strings.HasPrefix(title, "Remove duplicate"):
		want(strings.Contains(out, "Removed 1 duplicate") && strings.Count(doc, "the end") == 1, "dedupe")
	case strings.HasPrefix(title, "Sort lines by a number"):
		want(strings.HasPrefix(doc, "bob,10\nalice,3\n"), "numeric sort")
	case strings.HasPrefix(title, "Align assignments"):
		want(strings.Contains(doc, "\nuser_name = first_name + last_name\n") && strings.Contains(out, `Aligned 1 line(s) on "="`), "align")
	case strings.HasPrefix(title, "Total a column"):
		want(strings.Contains(out, "Rows: 2  Total: 13  Average: 6.50"), "column total")
	case strings.HasPrefix(title, "Sort the file with built-in"):
		a, b, c := strings.Index(doc, "alice,3"), strings.Index(doc, "bob,10"), strings.Index(doc, "user_name")
		want(a >= 0 && a < b && b < strings.Index(doc, "Order date") && strings.Index(doc, "The quick") < c, "sort via commands")
	case strings.HasPrefix(title, "Add a header"):
		ls := strings.Split(doc, "\n")
		want(strings.HasPrefix(ls[0], "# test.txt — edited ") && strings.HasSuffix(ls[0], "with KooperEdit "+Version) &&
			ls[1] == "" && strings.HasPrefix(ls[2], "The quick"), "header")
	case strings.HasPrefix(title, "Using built-in commands"):
		ls := strings.Split(doc, "\n")
		want(strings.HasPrefix(ls[0], "# The") && ls[0] == ls[1] && strings.HasPrefix(ls[3], "# user_name"), "keys + DupLine")
	}
}

func checkSnippet(t *testing.T, trig string, e *Editor) {
	doc := strings.TrimSuffix(e.Buf().Text(), "\n")
	fail := func(msg string) { t.Errorf("%s: %s\nmessage: %q\ndocument:\n%s", trig, msg, e.message, doc) }
	switch trig {
	case "cmd:ReplaceEverywhere":
		if !strings.HasPrefix(doc, "THE quick") || !strings.Contains(e.message, "replacement") {
			fail("replace everywhere")
		}
	case "cmd:WordCount", "key:Alt-2":
		if e.message != "Selection: 1 words, 1 lines, 5 characters" {
			fail("word count")
		}
	case "cmd:SqueezeSpaces":
		if strings.Contains(doc, "quick  ") {
			fail("squeeze")
		}
	case "cmd:TrimTrailing":
		if strings.Contains(doc, "last_name   ") || e.message != "Trimmed 1 line(s)" {
			fail("trim")
		}
	case "cmd:TitleCase", "key:Alt-4":
		if !strings.HasPrefix(doc, "The Quick brown") {
			fail("title case")
		}
	case "cmd:WrapSelection":
		if !strings.HasPrefix(doc, "The <b>quick</b> brown") {
			fail("wrap")
		}
	case "key:Alt-3":
		if !regexp.MustCompile(`^\d{4}-\d{2}-\d{2}The quick`).MatchString(doc) {
			fail("date")
		}
	case "cmd:FilterThrough":
		if !strings.HasPrefix(doc, "The quick") { // block "quick" sorted is unchanged
			fail("filter")
		}
	case "cmd:ToggleTodo", "key:Alt-9":
		if !strings.HasPrefix(doc, "- [ ] The quick") {
			fail("todo checkbox")
		}
	case "cmd:NextMatch", "key:Ctrl-K G":
		if e.Cursor().Line != 3 || e.message != "Line 4" {
			fail("next match")
		}
	case "cmd:ShowVersion":
		if !strings.HasPrefix(e.message, "KooperEdit "+VersionString()+" (") {
			fail("version message")
		}
	case "key:Alt-8":
		if !strings.HasPrefix(doc, "// TODO: The quick") {
			fail("snippet")
		}
	}
}

func TestScriptingCommandListUpToDate(t *testing.T) {
	data, err := os.ReadFile("../../SCRIPTING.md")
	if err != nil {
		t.Skip("SCRIPTING.md not present")
	}
	want, err := SpliceCommandList(string(data), CommandList())
	if err != nil {
		t.Fatal(err)
	}
	if want != string(data) {
		t.Fatal("SCRIPTING.md command list is out of date: run `make docs`")
	}
}
