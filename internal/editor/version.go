// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package editor

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"strings"
)

// Version is the KooperEdit release number (semantic versioning). Bump it,
// and add an entry at the top of Releases, for every release. The Makefile
// reads it from this file.
const Version = "1.0.0"

// RepoURL is the project's home on GitHub.
const RepoURL = "https://github.com/colboycolinmeeks/kooperedit"

// BuildDate is set at build time by the Makefile
// (-ldflags "-X github.com/colboycolinmeeks/kooperedit/internal/editor.BuildDate=...").
var BuildDate = ""

// Release describes one version for the "What's new" screen.
type Release struct {
	Version string
	Name    string
	Date    string
	Notes   []string // {braces} highlight text in the help viewer
}

// Releases lists every release, newest first. Releases[0] must be Version.
var Releases = []Release{
	{
		Version: "1.0.0",
		Name:    "First Release",
		Date:    "2026-12-04",
		Notes: []string{
			"The first public release of KooperEdit.",
			"",
			"── Editing ──",
			"  • The classic QEdit look: white on blue, pull-down menus ({Esc}), QEdit/WordStar keys.",
			"  • Character, line and column blocks; a scrap buffer; undo and redo; unkill ({Ctrl-U}).",
			"  • Find and replace with options (back, global, ignore case, whole words, regex).",
			"  • Incremental search, go to line/column, bracket matching, placemarks 0–9.",
			"  • Paragraph wrap, centring, case changes, sorting, ASCII chart, date and time.",
			"",
			"── Files and windows ──",
			"  • Many files at once, wildcards on the command line, and a built-in file explorer.",
			"  • Split windows, zoom, grow and shrink; optional backups when saving.",
			"",
			"── Keyboard and mouse ──",
			"  • Two layouts: QEdit (default) and VS Code ({ke --keys vscode} or Misc → VS Code keys).",
			"  • Shift+arrow selection, Ctrl-C/X/V/Z in the VS Code layout.",
			"  • Mouse support: click, drag to select, wheel scrolling and a right-click menu.",
			"",
			"── Scripting ──",
			"  • JavaScript (ES2022) scripting through the {editor} API: commands, keys, menus, hooks.",
			"  • {init.js} and scripts/*.js run at start-up.",
			"  • The script workspace ({Alt-Y}): document | script | output, {F5} runs the script.",
			"  • Ready-made example transforms: CSV ↔ JSON, pretty-print JSON, sort, dedupe and more.",
			"  • Keyboard macros: record, play, repeat, save and load.",
			"",
			"── Also ──",
			"  • Settings dialog, colour themes, line numbers, printing through any command.",
			"  • Help → What's new (this screen) and Help → About; {ke --version} on the command line.",
		},
	},
}

// ReleaseName is the name of the current release, e.g. "First Release".
func ReleaseName() string {
	for _, r := range Releases {
		if r.Version == Version {
			return r.Name
		}
	}
	return ""
}

// ReleaseDate is the date of the current release (YYYY-MM-DD).
func ReleaseDate() string {
	for _, r := range Releases {
		if r.Version == Version {
			return r.Date
		}
	}
	return ""
}

// VersionString is the one-line version, e.g. `1.0.0 "First Release"`.
func VersionString() string {
	if n := ReleaseName(); n != "" {
		return fmt.Sprintf("%s %q", Version, n)
	}
	return Version
}

// BuildInfo describes the binary: the git commit it was built from (when
// Go recorded it), the build date, the Go version and the platform.
type BuildInfo struct {
	Commit    string // short commit hash, "" if unknown
	Dirty     bool   // built from a working tree with uncommitted changes
	BuildDate string
	GoVersion string
	Platform  string
}

// GetBuildInfo collects the build information for this binary.
func GetBuildInfo() BuildInfo {
	bi := BuildInfo{BuildDate: BuildDate, GoVersion: runtime.Version(), Platform: runtime.GOOS + "/" + runtime.GOARCH}
	if info, ok := debug.ReadBuildInfo(); ok {
		// `go install …@version` records the module version but no git
		// details; a pseudo-version such as v1.0.1-0.2026…-abcdef123456
		// still names the commit.
		if v := info.Main.Version; v != "" && v != "(devel)" {
			bi.Commit = v + " (go install)"
		}
		for _, s := range info.Settings {
			switch s.Key {
			case "vcs.revision":
				bi.Commit = s.Value
				if len(bi.Commit) > 12 {
					bi.Commit = bi.Commit[:12]
				}
			case "vcs.modified":
				bi.Dirty = s.Value == "true"
			case "vcs.time":
				if bi.BuildDate == "" {
					bi.BuildDate = s.Value + " (commit time)"
				}
			}
		}
	}
	return bi
}

// VersionReport is the multi-line text printed by `ke --version` and shown
// (with {braces} for highlighting) by Help → About.
func VersionReport(braces bool) []string {
	hl := func(s string) string {
		if braces {
			return "{" + s + "}"
		}
		return s
	}
	bi := GetBuildInfo()
	unknown := func(s string) string {
		if s == "" {
			return "unknown"
		}
		return s
	}
	commit := unknown(bi.Commit)
	if bi.Dirty {
		commit += " (modified)"
	}
	lines := []string{
		"KooperEdit " + hl(VersionString()),
		"A QEdit style text editor for the terminal, scriptable in JavaScript.",
		"",
		"  Version:     " + hl(Version),
		"  Release:     " + unknown(ReleaseName()),
		"  Released:    " + unknown(ReleaseDate()),
		"  Commit:      " + commit,
		"  Built:       " + unknown(bi.BuildDate),
		"  Go:          " + bi.GoVersion,
		"  Platform:    " + bi.Platform,
		"  Config dir:  " + ConfigDir(),
		"",
		"Copyright 2026 Colin Meeks. Licensed under the Apache License 2.0.",
		"Source, releases and issues: " + RepoURL,
	}
	return lines
}

// ReleaseNotesMarkdown renders the notes for version (the current Version
// if empty) as Markdown, for the GitHub release page.
func ReleaseNotesMarkdown(version string) (string, error) {
	if version == "" {
		version = Version
	}
	version = strings.TrimPrefix(version, "v")
	for _, r := range Releases {
		if r.Version == version {
			return fmt.Sprintf("**KooperEdit %s — %s** (%s)\n\n", r.Version, r.Name, r.Date) +
				notesMarkdown(r.Notes, "###"), nil
		}
	}
	return "", fmt.Errorf("no release notes for version %q in internal/editor/version.go", version)
}

// ChangelogMarkdown renders every release as CHANGELOG.md (`make docs`).
func ChangelogMarkdown() string {
	var sb strings.Builder
	sb.WriteString("# Changelog\n\n")
	sb.WriteString("<!-- Generated by `make docs` (ke --changelog) from Releases in internal/editor/version.go. Do not edit by hand. -->\n\n")
	sb.WriteString("All notable changes to KooperEdit are listed here, newest first. The same\n")
	sb.WriteString("notes are shown in the editor under **Help → What's new**. Versions follow\n")
	sb.WriteString("[semantic versioning](https://semver.org); downloads are on the\n")
	sb.WriteString("[releases page](" + RepoURL + "/releases).\n")
	for _, r := range Releases {
		fmt.Fprintf(&sb, "\n## [%s](%s/releases/tag/v%s) — %s (%s)\n\n", r.Version, RepoURL, r.Version, r.Name, r.Date)
		sb.WriteString(notesMarkdown(r.Notes, "###"))
	}
	return sb.String()
}

// notesMarkdown converts release notes written for the help viewer to
// Markdown: "── Title ──" lines become headings, "•" bullets become list
// items, and {braces} become code.
func notesMarkdown(notes []string, heading string) string {
	var sb strings.Builder
	for _, n := range notes {
		n = strings.NewReplacer("{", "`", "}", "`").Replace(n)
		t := strings.TrimSpace(n)
		switch {
		case strings.HasPrefix(t, "──"):
			fmt.Fprintf(&sb, "\n%s %s\n\n", heading, strings.TrimSpace(strings.Trim(t, "─ ")))
		case strings.HasPrefix(t, "•"):
			fmt.Fprintf(&sb, "- %s\n", strings.TrimSpace(strings.TrimPrefix(t, "•")))
		case t == "":
		default:
			fmt.Fprintf(&sb, "%s\n", t)
		}
	}
	return sb.String()
}

// whatsNewLines renders Releases for the help viewer.
func whatsNewLines() []string {
	var out []string
	for i, r := range Releases {
		if i > 0 {
			out = append(out, "")
		}
		title := fmt.Sprintf("Version %s — %s (%s)", r.Version, r.Name, r.Date)
		out = append(out, "{"+title+"}", strings.Repeat("═", len([]rune(title))), "")
		out = append(out, r.Notes...)
	}
	return out
}

func cmdWhatsNew(e *Editor) {
	e.ShowText("What's new in KooperEdit "+Version, whatsNewLines())
}

func cmdAbout(e *Editor) {
	lines := VersionReport(true)
	lines = append(lines, "",
		"Press {F1} for help, or see Help → What's new for the release notes.")
	e.ShowText("About KooperEdit", lines)
}
