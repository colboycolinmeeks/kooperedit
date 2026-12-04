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

func screenText(s tcell.SimulationScreen) string {
	cells, w, _ := s.GetContents()
	var sb strings.Builder
	for i, c := range cells {
		if i > 0 && i%w == 0 {
			sb.WriteByte('\n')
		}
		if len(c.Runes) > 0 {
			sb.WriteRune(c.Runes[0])
		} else {
			sb.WriteByte(' ')
		}
	}
	return sb.String()
}

func TestVersionAndReleases(t *testing.T) {
	if !regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(Version) {
		t.Fatalf("Version %q is not MAJOR.MINOR.PATCH", Version)
	}
	if len(Releases) == 0 || Releases[0].Version != Version {
		t.Fatal("Releases[0] must describe the current Version")
	}
	if ReleaseName() != "First Release" && Version == "1.0.0" {
		t.Fatalf("release name %q", ReleaseName())
	}
	seen := map[string]bool{}
	for _, r := range Releases {
		if seen[r.Version] || r.Name == "" || len(r.Notes) == 0 ||
			!regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`).MatchString(r.Date) {
			t.Fatalf("bad release entry %+v", r)
		}
		seen[r.Version] = true
	}
	if got := VersionString(); got != Version+` "`+ReleaseName()+`"` {
		t.Fatalf("VersionString %q", got)
	}
	rep := strings.Join(VersionReport(false), "\n")
	for _, want := range []string{"KooperEdit " + Version, "Release:     " + ReleaseName(), "Platform:", "Go:"} {
		if !strings.Contains(rep, want) {
			t.Fatalf("version report lacks %q:\n%s", want, rep)
		}
	}
	if strings.ContainsAny(rep, "{}") {
		t.Fatal("plain version report contains highlight braces")
	}
}

func TestReadmeMentionsVersion(t *testing.T) {
	data, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Skip("README.md not present")
	}
	if !strings.Contains(string(data), Version) {
		t.Fatalf("README.md does not mention version %s", Version)
	}
}

func TestHelpMenuAndCommands(t *testing.T) {
	e, s := newTestEditor(t, "x\n")
	var help *Menu
	for _, m := range e.menus {
		if m.Title == "&Help" {
			help = m
		}
	}
	if help == nil {
		t.Fatal("no Help menu")
	}
	cmds := map[string]bool{}
	for _, it := range help.Items {
		cmds[it.Cmd] = true
	}
	for _, c := range []string{"Help", "WhatsNew", "About"} {
		if !cmds[c] {
			t.Errorf("Help menu lacks %s", c)
		}
	}
	// The last menu title must fit on an 80 column screen.
	_, last := hotkey(e.menus[len(e.menus)-1].Title)
	if end := e.menuX(len(e.menus)-1) + len(last) + 2; end > 80 {
		t.Fatalf("menu bar is %d columns wide", end)
	}

	check := func(cmd string, want ...string) {
		t.Helper()
		s.InjectKey(tcell.KeyEscape, 0, 0) // close the text window after it is drawn
		e.Exec(cmd)
		seen := screenText(s) // the last frame drawn: the text window
		for _, w := range want {
			if !strings.Contains(seen, w) {
				t.Fatalf("%s: screen lacks %q:\n%s", cmd, w, seen)
			}
		}
	}
	check("WhatsNew", "What's new in KooperEdit "+Version, "First Release")
	check("About", "About KooperEdit", Version, "Platform:")
	check("Help", "KooperEdit "+Version)
}

func TestSplashShowsVersion(t *testing.T) {
	t.Setenv("KOOPEREDIT_HOME", t.TempDir())
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	s.SetSize(80, 25)
	e := New(s)
	e.drawAll()
	scr := screenText(s)
	if !strings.Contains(scr, "Version "+Version+" · "+ReleaseName()) || !strings.Contains(scr, "K o o p e r E d i t") {
		t.Fatalf("opening screen lacks the version:\n%s", scr)
	}
}

func TestScriptVersionAPI(t *testing.T) {
	e, _ := newTestEditor(t, "x\n")
	v, err := e.script.Eval(`const v = editor.version(); v.version + "|" + v.name + "|" + v.date + "|" + typeof v.platform`)
	if err != nil {
		t.Fatal(err)
	}
	if want := Version + "|" + ReleaseName() + "|" + ReleaseDate() + "|string"; v != want {
		t.Fatalf("editor.version() = %q, want %q", v, want)
	}
}

func TestReleaseNotesMarkdown(t *testing.T) {
	md, err := ReleaseNotesMarkdown("v" + Version)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"**KooperEdit " + Version + " — " + ReleaseName() + "**", "\n### Editing\n", "\n- ", "`ke --version`"} {
		if !strings.Contains(md, want) {
			t.Fatalf("release notes lack %q:\n%s", want, md)
		}
	}
	if strings.ContainsAny(md, "{}•") {
		t.Fatalf("release notes contain viewer markup:\n%s", md)
	}
	if _, err := ReleaseNotesMarkdown("0.0.1"); err == nil {
		t.Fatal("expected an error for an unknown version")
	}
}
