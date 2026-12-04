// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

// KooperEdit: a QEdit style text editor for the terminal, scriptable in JavaScript.
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/gdamore/tcell/v2"

	"github.com/colboycolinmeeks/kooperedit/internal/editor"
)

func usage() {
	fmt.Println(`KooperEdit ` + editor.VersionString() + ` — a QEdit style text editor

Usage: ke [options] [+line] [file ...]

  +N, -nN      start at line N in the first file
  -s FILE      run a JavaScript file after loading files
  -k, --keys LAYOUT
               keyboard layout: qedit (default) or vscode (remembered)
  -h, --help   show this help
  --version    show the version, release and build information

Files may contain wildcards ("*.go") which open a pick list.
Config: ` + editor.ConfigDir() + `/init.js and scripts/*.js are run at startup.
Press Esc in the editor for the menus, F1 for help.`)
}

func main() {
	var files []string
	startLine := 0
	var scripts []string
	keys := ""
	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "-h" || a == "--help" || a == "-?":
			usage()
			return
		case a == "--update-command-list" && i+1 < len(args): // used by `make docs`
			p := args[i+1]
			data, err := os.ReadFile(p)
			if err == nil {
				var out string
				if out, err = editor.SpliceCommandList(string(data), editor.CommandList()); err == nil {
					err = os.WriteFile(p, []byte(out), 0o644)
				}
			}
			if err != nil {
				fmt.Fprintln(os.Stderr, "ke:", err)
				os.Exit(1)
			}
			return
		case a == "--release-notes": // used by `make release-notes`: ke --release-notes [VERSION]
			v := ""
			if i+1 < len(args) {
				v = args[i+1]
			}
			notes, err := editor.ReleaseNotesMarkdown(v)
			if err != nil {
				fmt.Fprintln(os.Stderr, "ke:", err)
				os.Exit(1)
			}
			fmt.Print(notes)
			return
		case a == "--changelog": // used by `make docs`
			fmt.Print(editor.ChangelogMarkdown())
			return
		case a == "--command-reference": // used by `make docs`
			fmt.Print(editor.CommandReference())
			return
		case a == "--version":
			fmt.Println(strings.Join(editor.VersionReport(false), "\n"))
			return
		case (a == "-k" || a == "--keys") && i+1 < len(args):
			keys = args[i+1]
			i++
		case strings.HasPrefix(a, "--keys="):
			keys = strings.TrimPrefix(a, "--keys=")
		case a == "-s" && i+1 < len(args):
			scripts = append(scripts, args[i+1])
			i++
		case strings.HasPrefix(a, "+") && len(a) > 1:
			startLine, _ = strconv.Atoi(a[1:])
		case strings.HasPrefix(a, "-n") && len(a) > 2:
			startLine, _ = strconv.Atoi(a[2:])
		case a == "--":
			files = append(files, args[i+1:]...)
			i = len(args)
		default:
			files = append(files, a)
		}
	}

	screen, err := tcell.NewScreen()
	if err != nil {
		fmt.Fprintln(os.Stderr, "ke:", err)
		os.Exit(1)
	}
	if err := screen.Init(); err != nil {
		fmt.Fprintln(os.Stderr, "ke:", err)
		os.Exit(1)
	}
	screen.SetStyle(editor.DefaultTheme().Text)
	defer func() {
		if r := recover(); r != nil {
			screen.Fini()
			panic(r)
		}
		screen.Fini()
	}()

	screen.EnablePaste()
	ed := editor.New(screen)
	settingsErr := ed.LoadSettings()
	if keys != "" {
		if err := ed.SetKeymap(keys); err != nil {
			screen.Fini()
			fmt.Fprintln(os.Stderr, "ke:", err)
			os.Exit(2)
		}
	}
	ed.ApplyMouse()
	sc := ed.InitScripting()
	scriptErr := sc.LoadStartup()

	if len(files) == 0 {
		// QEdit asks for the file(s) to edit when started without arguments.
		// Enter on an empty line opens the file explorer; Esc quits.
		files = ed.PromptFiles("File(s) to edit (Enter to browse, Esc to quit):")
		if len(files) == 0 {
			return
		}
	}
	for _, f := range files {
		ed.EditSpec(f)
	}
	if len(ed.Buffers) == 0 {
		return
	}
	if startLine > 0 {
		ed.GotoLine(startLine)
	}
	if ed.StatusMessage() == "" { // keep messages such as "New file: …"
		ed.Message("KooperEdit %s · see Help → What's new", editor.VersionString())
	}
	for _, s := range scripts {
		if err := sc.RunFile(s); err != nil {
			ed.Error("%v", err)
		}
	}
	if settingsErr != nil {
		ed.Error("Settings: %v", settingsErr)
	}
	if scriptErr != nil {
		ed.Error("Startup script: %v", scriptErr)
	}
	ed.Run()
}
