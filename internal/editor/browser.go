// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package editor

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
)

type browseEntry struct {
	name  string
	dir   bool
	size  int64
	mtime time.Time
}

// readDirEntries lists dir: ".." first, then directories, then files that
// match pattern. Hidden entries are skipped unless showHidden.
func readDirEntries(dir, pattern string, showHidden bool) ([]browseEntry, error) {
	des, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var dirs, files []browseEntry
	for _, de := range des {
		name := de.Name()
		if !showHidden && strings.HasPrefix(name, ".") {
			continue
		}
		info, err := os.Stat(filepath.Join(dir, name)) // follows symlinks
		if err != nil {
			continue
		}
		be := browseEntry{name: name, dir: info.IsDir(), size: info.Size(), mtime: info.ModTime()}
		if be.dir {
			dirs = append(dirs, be)
			continue
		}
		if ok, _ := filepath.Match(pattern, name); ok || pattern == "" || pattern == "*" {
			files = append(files, be)
		}
	}
	less := func(l []browseEntry) func(i, j int) bool {
		return func(i, j int) bool { return strings.ToLower(l[i].name) < strings.ToLower(l[j].name) }
	}
	sort.Slice(dirs, less(dirs))
	sort.Slice(files, less(files))
	var out []browseEntry
	if filepath.Dir(dir) != dir {
		out = append(out, browseEntry{name: "..", dir: true})
	}
	return append(append(out, dirs...), files...), nil
}

func humanSize(n int64) string {
	switch {
	case n < 1024:
		return fmt.Sprintf("%d", n)
	case n < 1024*1024:
		return fmt.Sprintf("%.1fK", float64(n)/1024)
	case n < 1024*1024*1024:
		return fmt.Sprintf("%.1fM", float64(n)/(1024*1024))
	}
	return fmt.Sprintf("%.1fG", float64(n)/(1024*1024*1024))
}

// BrowseFile shows a navigable file explorer starting in dir, listing files
// that match pattern ("*" for all). It returns the chosen file's path, or ""
// if cancelled.
func (e *Editor) BrowseFile(title, dir, pattern string) string {
	if e.screen == nil {
		return ""
	}
	if dir == "" {
		dir = cwd()
	}
	if abs, err := filepath.Abs(expandHome(dir)); err == nil {
		dir = abs
	}
	if pattern == "" {
		pattern = "*"
	}
	showHidden := false
	var entries []browseEntry
	sel, top := 0, 0
	typed := ""
	errMsg := ""

	load := func(newDir, selectName string) bool {
		list, err := readDirEntries(newDir, pattern, showHidden)
		if err != nil {
			errMsg = err.Error()
			return false
		}
		dir, entries, sel, top, typed, errMsg = newDir, list, 0, 0, "", ""
		for i, en := range entries {
			if en.name == selectName {
				sel = i
				break
			}
		}
		if selectName == "" && len(entries) > 1 && entries[0].name == ".." {
			sel = 1
		}
		return true
	}
	if !load(dir, "") {
		// Unreadable start directory: fall back to the working directory.
		if !load(cwd(), "") {
			e.Error("%s", errMsg)
			return ""
		}
	}

	var x, y, w, h, rows int
	geometry := func() {
		w = min(e.W-2, 100)
		h = e.H - 2
		x = (e.W - w) / 2
		y = 1
		rows = max(1, h-4) // box border + path line + hint line
	}
	draw := func() {
		geometry()
		e.drawBox(x, y, w, h, title, e.Theme.Box)
		// Current directory (and filter) on the first row.
		path := dir
		if pattern != "*" {
			path = filepath.Join(dir, pattern)
		}
		pr := []rune(path)
		if len(pr) > w-4 {
			pr = append([]rune{'…'}, pr[len(pr)-(w-5):]...)
		}
		e.fill(x+1, y+1, w-2, ' ', e.Theme.Box)
		e.put(x+2, y+1, string(pr), e.Theme.BoxTitle)
		if sel < top {
			top = sel
		}
		if sel >= top+rows {
			top = sel - rows + 1
		}
		for i := 0; i < rows; i++ {
			ry := y + 2 + i
			e.fill(x+1, ry, w-2, ' ', e.Theme.Box)
			k := top + i
			if k >= len(entries) {
				continue
			}
			en := entries[k]
			s := e.Theme.Box
			if k == sel {
				s = e.Theme.MenuSel
			}
			e.fill(x+1, ry, w-2, ' ', s)
			name := en.name
			info := ""
			if en.dir {
				name += string(filepath.Separator)
				if en.name != ".." {
					info = "<DIR>"
				}
			} else {
				info = humanSize(en.size)
			}
			if !en.mtime.IsZero() {
				info = fmt.Sprintf("%8s  %s", info, en.mtime.Format("2006-01-02 15:04"))
			}
			nameW := w - 4 - len([]rune(info)) - 2
			nr := []rune(name)
			if len(nr) > nameW && nameW > 1 {
				nr = append(nr[:nameW-1], '…')
			}
			e.put(x+2, ry, string(nr), s)
			e.put(x+w-2-len([]rune(info)), ry, info, s)
		}
		hint := " Enter open · Backspace up · ~ home · . hidden · type to jump · Esc cancel "
		if errMsg != "" {
			hint = " " + errMsg + " "
		}
		e.fill(x+1, y+h-2, w-2, ' ', e.Theme.Box)
		hs := e.Theme.BoxTitle
		if errMsg != "" {
			hs = e.Theme.Error
		}
		e.put(x+2, y+h-2, hint, hs)
		e.screen.HideCursor()
	}
	e.pushOverlay(draw)
	defer e.popOverlay()

	for {
		e.drawAll()
		ev := e.nextKey()
		if ev == nil {
			return ""
		}
		geometry()
		name := KeyName(ev)
		switch name {
		case "Escape":
			return ""
		case "Enter", "Right":
			if len(entries) == 0 {
				continue
			}
			en := entries[sel]
			if en.name == ".." {
				load(filepath.Dir(dir), filepath.Base(dir))
				continue
			}
			p := filepath.Join(dir, en.name)
			if en.dir {
				load(p, "")
				continue
			}
			if name == "Enter" {
				return p
			}
		case "Backspace", "Left":
			if typed != "" && name == "Backspace" {
				typed = typed[:len(typed)-1]
				continue
			}
			if parent := filepath.Dir(dir); parent != dir {
				load(parent, filepath.Base(dir))
			}
		case "Up", "Ctrl-E":
			sel = max(0, sel-1)
			typed = ""
		case "Down", "Ctrl-X":
			sel = min(len(entries)-1, sel+1)
			typed = ""
		case "PgUp", "Ctrl-R":
			sel = max(0, sel-rows)
		case "PgDn", "Ctrl-C":
			sel = min(len(entries)-1, sel+rows)
		case "Home", "Ctrl-PgUp":
			sel = 0
		case "End", "Ctrl-PgDn":
			sel = len(entries) - 1
		default:
			if ev.Key() != tcell.KeyRune || ev.Modifiers()&tcell.ModAlt != 0 {
				continue
			}
			r := ev.Rune()
			switch {
			case r == '~' && typed == "":
				if h, err := os.UserHomeDir(); err == nil {
					load(h, "")
				}
			case r == '.' && typed == "":
				showHidden = !showHidden
				cur := ""
				if sel < len(entries) {
					cur = entries[sel].name
				}
				load(dir, cur)
			case (r == '/' || r == '\\') && typed == "":
				load(filepath.VolumeName(dir)+string(filepath.Separator), "")
			default:
				typed += strings.ToLower(string(r))
				for i, en := range entries {
					if strings.HasPrefix(strings.ToLower(en.name), typed) {
						sel = i
						break
					}
				}
			}
		}
	}
}

// promptFile asks for a file name; pressing Enter on an empty line opens the
// file explorer instead. Returns the file names entered, or nil if cancelled.
func (e *Editor) promptFile(title string) []string {
	s, ok := e.Prompt(title, "", "file")
	if !ok {
		return nil
	}
	if strings.TrimSpace(s) == "" {
		if p := e.BrowseFile("Select File", e.browseStartDir(), "*"); p != "" {
			return []string{p}
		}
		return nil
	}
	return strings.Fields(s)
}

// PromptFiles is promptFile for use at startup.
func (e *Editor) PromptFiles(title string) []string { return e.promptFile(title) }

// browseStartDir is the directory of the current file, or the working dir.
func (e *Editor) browseStartDir() string {
	if len(e.Windows) > 0 && e.Buf().Filename != "" {
		return filepath.Dir(e.Buf().Filename)
	}
	return cwd()
}

// resolveSpec turns a typed file spec into a single file path, opening the
// explorer for directories and wildcards. Returns "" if cancelled.
func (e *Editor) resolveSpec(spec string) string {
	spec = expandHome(spec)
	if isDir(spec) {
		return e.BrowseFile("Select File", spec, "*")
	}
	if hasWild(spec) {
		dir, pat := filepath.Split(spec)
		if hasWild(dir) {
			// Wildcards in directory names: browse from the first fixed part.
			dir, pat = cwd(), "*"
		}
		return e.BrowseFile("Select File", dir, pat)
	}
	return spec
}
