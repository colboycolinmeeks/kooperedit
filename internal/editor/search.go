// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package editor

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/gdamore/tcell/v2"
)

type findState struct {
	pattern  string
	replace  string
	opts     string
	replMode bool
	valid    bool
}

type highlight struct {
	buf        *Buffer
	line, s, e int
}

var matchHL *highlight

func compileFind(pattern, opts string) (*regexp.Regexp, error) {
	o := strings.ToUpper(opts)
	p := pattern
	if !strings.Contains(o, "X") {
		p = regexp.QuoteMeta(p)
	}
	if strings.Contains(o, "W") {
		p = `\b` + p + `\b`
	}
	if strings.Contains(o, "I") {
		p = "(?i)" + p
	}
	return regexp.Compile(p)
}

// byteToRune converts a byte offset in s to a rune index.
func byteToRune(s string, b int) int { return len([]rune(s[:b])) }

// findNext searches from p. Returns line, start, end (rune indices).
func (e *Editor) findNext(re *regexp.Regexp, from Pos, back bool, lo, hi int) (int, int, int, bool) {
	b := e.Buf()
	if back {
		for ln := from.Line; ln >= lo; ln-- {
			s := string(b.Line(ln))
			ms := re.FindAllStringIndex(s, -1)
			for i := len(ms) - 1; i >= 0; i-- {
				st := byteToRune(s, ms[i][0])
				if ln == from.Line && st >= from.Col {
					continue
				}
				return ln, st, byteToRune(s, ms[i][1]), true
			}
		}
		return 0, 0, 0, false
	}
	for ln := from.Line; ln <= hi; ln++ {
		s := string(b.Line(ln))
		startByte := 0
		if ln == from.Line {
			r := []rune(s)
			if from.Col > len(r) {
				continue
			}
			startByte = len(string(r[:from.Col]))
		}
		m := re.FindStringIndex(s[startByte:])
		if m != nil {
			return ln, byteToRune(s, startByte+m[0]), byteToRune(s, startByte+m[1]), true
		}
	}
	return 0, 0, 0, false
}

func (e *Editor) doFind(repeat bool) {
	f := &e.find
	re, err := compileFind(f.pattern, f.opts)
	if err != nil {
		e.Error("Bad pattern: %v", err)
		return
	}
	o := strings.ToUpper(f.opts)
	back := strings.Contains(o, "B")
	lo, hi := 0, e.Buf().LineCount()-1
	if strings.Contains(o, "L") && e.Block.Type != BlockNone && e.Block.Buf == e.Buf() {
		s, en, _ := e.normBlock(e.Buf())
		lo, hi = s.Line, en.Line
	}
	from := e.Cursor()
	if strings.Contains(o, "G") && !repeat {
		if back {
			from = Pos{hi, len(e.Buf().Line(hi)) + 1}
		} else {
			from = Pos{lo, 0}
		}
	} else if repeat && !back {
		from.Col++
	}
	if from.Line < lo {
		from = Pos{lo, 0}
	}
	if from.Line > hi {
		from = Pos{hi, len(e.Buf().Line(hi))}
	}
	if f.replMode {
		e.doReplace(re, from, back, lo, hi, strings.Contains(o, "N"))
		return
	}
	ln, s, en, ok := e.findNext(re, from, back, lo, hi)
	if !ok {
		e.Error("%q not found", f.pattern)
		return
	}
	e.savePos()
	e.setCursor(Pos{ln, s})
	matchHL = &highlight{e.Buf(), ln, s, en}
	e.ensureVisible()
}

func (e *Editor) doReplace(re *regexp.Regexp, from Pos, back bool, lo, hi int, noPrompt bool) {
	b := e.Buf()
	count := 0
	pos := from
	isRegex := strings.Contains(strings.ToUpper(e.find.opts), "X")
	b.BeginGroup("", e.Cursor())
	defer func() {
		b.EndGroup(e.Cursor())
		matchHL = nil
		e.Message("%d change(s) made", count)
	}()
	for {
		ln, s, en, ok := e.findNext(re, pos, back, lo, hi)
		if !ok {
			return
		}
		e.setCursor(Pos{ln, s})
		matchHL = &highlight{b, ln, s, en}
		replaceIt := true
		stop := false
		if !noPrompt {
			e.ensureVisible()
			e.Win().Top = max(0, min(e.Win().Top, ln))
			switch e.Ask("Replace (Yes/No/Only/Rest/Quit): ", "YNORQ") {
			case 'Y':
			case 'N':
				replaceIt = false
			case 'O':
				stop = true
			case 'R':
				noPrompt = true
			default:
				return
			}
		}
		next := Pos{ln, en}
		if replaceIt {
			line := string(b.Line(ln))
			r := []rune(line)
			matched := string(r[s:en])
			repl := e.find.replace
			if isRegex {
				m := re.FindStringSubmatchIndex(matched)
				if m != nil {
					repl = string(re.ExpandString(nil, e.find.replace, matched, m))
				}
			}
			b.Delete(Pos{ln, s}, Pos{ln, en})
			end := b.Insert(Pos{ln, s}, repl)
			count++
			next = end
			if s == en { // empty match: avoid infinite loop
				next.Col++
			}
		} else if s == en {
			next.Col++
		}
		if back {
			next = Pos{ln, s}
		}
		pos = next
		if stop {
			return
		}
	}
}

func cmdFind(e *Editor) {
	s, ok := e.Prompt("Search for:", e.find.pattern, "find")
	if !ok || s == "" {
		return
	}
	o, ok := e.Prompt("Options [BGLIWX] (Back Global Local Ignore-case Words regeX):", e.find.opts, "findopts")
	if !ok {
		return
	}
	e.find = findState{pattern: s, opts: o, valid: true}
	e.doFind(false)
}

func cmdReplace(e *Editor) {
	s, ok := e.Prompt("Search for:", e.find.pattern, "find")
	if !ok || s == "" {
		return
	}
	r, ok := e.Prompt("Replace with:", e.find.replace, "replace")
	if !ok {
		return
	}
	o, ok := e.Prompt("Options [BGLINWX] (Back Global Local Ignore-case No-prompt Words regeX):", e.find.opts, "replopts")
	if !ok {
		return
	}
	e.find = findState{pattern: s, replace: r, opts: o, replMode: true, valid: true}
	e.doFind(false)
}

func cmdRepeatFind(e *Editor) {
	if !e.find.valid {
		e.Exec("Find")
		return
	}
	e.doFind(true)
}

func cmdISearch(e *Editor) {
	origin := e.Cursor()
	pattern := ""
	cur := origin
	for {
		e.Message("I-Search: %s", pattern)
		e.ensureVisible()
		e.drawAll()
		ev := e.nextKey()
		if ev == nil {
			return
		}
		next := false
		switch KeyName(ev) {
		case "Escape":
			e.setCursor(origin)
			matchHL = nil
			e.message = ""
			return
		case "Enter":
			e.find = findState{pattern: pattern, opts: "I", valid: true}
			e.message = ""
			e.savePos()
			return
		case "Backspace":
			if pattern != "" {
				r := []rune(pattern)
				pattern = string(r[:len(r)-1])
			}
			cur = origin
		case "Ctrl-L", "Down":
			next = true
		default:
			if ev.Key() == tcell.KeyRune {
				pattern += string(ev.Rune())
			} else {
				e.message = ""
				return
			}
		}
		if pattern == "" {
			matchHL = nil
			e.setCursor(origin)
			continue
		}
		re, err := compileFind(pattern, "I")
		if err != nil {
			continue
		}
		from := cur
		if next {
			from.Col++
		}
		ln, s, en, ok := e.findNext(re, from, false, 0, e.Buf().LineCount()-1)
		if !ok {
			e.Message("I-Search: %s  [not found]", pattern)
			if e.screen != nil {
				e.screen.Beep()
			}
			e.drawAll()
			continue
		}
		cur = Pos{ln, s}
		e.setCursor(cur)
		matchHL = &highlight{e.Buf(), ln, s, en}
	}
}

func (h *highlight) String() string { return fmt.Sprintf("%d:%d-%d", h.line, h.s, h.e) }
