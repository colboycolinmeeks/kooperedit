# KooperEdit (`ke`)

[![CI](https://github.com/colboycolinmeeks/kooperedit/actions/workflows/ci.yml/badge.svg)](https://github.com/colboycolinmeeks/kooperedit/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/colboycolinmeeks/kooperedit)](https://github.com/colboycolinmeeks/kooperedit/releases/latest)
[![License: Apache 2.0](https://img.shields.io/badge/license-Apache%202.0-blue.svg)](LICENSE)

**Version 1.0.0 — "First Release"** (2026-12-04)

A terminal text editor written in Go, modelled on SemWare's classic DOS editor
**QEdit**, with the white-on-blue look, pull-down menus, QEdit/WordStar keys,
line, column and character blocks, keyboard macros and split windows. It adds:

- an optional **VS Code keyboard layout**, with Shift+arrow selection and
  `Ctrl-C/X/V/Z`;
- **mouse support**, including a right-click menu;
- a built-in **file explorer**;
- **JavaScript scripting** for automation and customisation;
- a **script workspace**: a split screen where you write JavaScript that
  cleans up or converts the document beside it, with an output pane.

## Installing

**Download a release.** The [releases page](https://github.com/colboycolinmeeks/kooperedit/releases/latest) has
archives for Linux, macOS (Intel and Apple Silicon), Windows and FreeBSD.
Unpack one and put `ke` (`ke.exe` on Windows) somewhere on your `PATH`:

```sh
tar -xzf ke-1.0.0-linux-amd64.tar.gz
sudo install ke-1.0.0-linux-amd64/ke /usr/local/bin/
```

Check the download against `SHA256SUMS` from the same page with
`sha256sum -c SHA256SUMS --ignore-missing` (`shasum -a 256 -c` on macOS).
The macOS binaries aren't signed: if macOS refuses to open `ke`, run
`xattr -d com.apple.quarantine ke` once.

**With Go:**

```sh
go install github.com/colboycolinmeeks/kooperedit/cmd/ke@latest
```

**From source:**

```sh
git clone https://github.com/colboycolinmeeks/kooperedit.git
cd kooperedit
make                 # builds ./bin/ke
make install         # copies ke to /usr/local/bin (PREFIX=~/.local for your home dir)
```

Then:

```sh
ke notes.txt         # or just: ke   (asks for a file; Enter opens the explorer)
```

Press **Esc** (QEdit layout) or **F10** (VS Code layout) for the menus, and
**F1** for help (in the VS Code layout F1 is the command palette).

## Version

The version is shown on the opening screen, at the top of the help screen,
and in **Help → About**. **Help → What's new** lists the changes in this
release. From the command line:

```
$ ke --version
KooperEdit 1.0.0 "First Release"
A QEdit style text editor for the terminal, scriptable in JavaScript.

  Version:     1.0.0
  Release:     First Release
  Released:    2026-12-04
  Commit:      eb7ebfae86fc
  Built:       2026-12-04T20:22:37Z
  Go:          go1.26.0
  Platform:    darwin/arm64
  Config dir:  /Users/you/.config/kooperedit
```

Scripts can read the same details with `editor.version()`.

### What's new in 1.0.0 ("First Release")

The first public release:

- the classic QEdit editing model: white-on-blue screen, pull-down menus,
  QEdit/WordStar keys, character, line and column blocks, macros and split
  windows;
- a VS Code keyboard layout, mouse support and a file explorer;
- JavaScript scripting, `init.js`, and the script workspace with ready-made
  examples;
- a **Help** menu with help, the command list, What's new and About.

## Highlights

| | QEdit layout (default) | VS Code layout |
|---|---|---|
| Menus | `Esc` | `F10`, `Esc`, `Alt`+menu letter |
| Open file / explorer | `Alt-E` (Enter on the empty prompt browses) | `Ctrl-O`, `Ctrl-P` |
| Save / quit | `Ctrl-K S` / `Alt-X` | `Ctrl-S` / `Ctrl-Q` |
| Select | `Alt-A` / `Alt-L` / `Alt-K` (char/line/column), `Shift`+arrows | `Shift`+arrows, `Ctrl-A`, `Ctrl-L`, `Ctrl-D` |
| Copy / cut / paste | `Ctrl-Ins` / `Shift-Del` / `Shift-Ins`, `Alt-C` / `Alt-M` (copy/move block) | `Ctrl-C` / `Ctrl-X` / `Ctrl-V` |
| Undo / redo | `Alt-Backspace` / `Ctrl-Q O` (plus QEdit's `Ctrl-U` unkill) | `Ctrl-Z` / `Ctrl-Y` |
| Find / replace / again | `Ctrl-Q F` / `Ctrl-Q A` / `Ctrl-L` | `Ctrl-F` / `Ctrl-R` / `F3` |
| Script workspace | `Alt-Y`, then `F5` to run (or **Script → Run**) | same |
| Line numbers on/off | `F12`, `Ctrl-K N` | `F12` |
| Help / What's new / About | `F1`, **Help** menu | `Ctrl-K H`, **Help** menu (`Alt-H`) |

Switch layouts with **Misc → VS Code keys**, in **Settings**, or with
`ke --keys vscode`. The choice is remembered.

## Script workspace

Open and close it with **Alt-Y** or from the **Script** menu.

```
┌──────────────────────┬──────────────────────┐
│ document             │ script (JavaScript)  │
│ (what the script     │                      │
│  works on)           ├──────────────────────┤
│                      │ output               │
└──────────────────────┴──────────────────────┘
```

- **F5** runs the script against the document.
- A whole run is **one undo step** in the document.
- `print()` and `console.log()` write to the output pane.
- If the script fails, the cursor jumps to the line with the error.
- **Script → Examples** has ready-made scripts:
  - tidy whitespace;
  - CSV → JSON, JSON → CSV and CSV → Markdown table;
  - pretty-print JSON;
  - sort and remove duplicate lines;
  - several regex rules in one pass;
  - extract matches;
  - INI → JSON;
  - lines → SQL;
  - number lines;
  - statistics.

```js
// Convert "key=value" lines to JSON in a new document
const obj = {};
for (const l of editor.lines()) {
  const m = l.match(/^\s*([^=#]+?)\s*=\s*(.*)$/);
  if (m) obj[m[1]] = m[2];
}
editor.newDocument(JSON.stringify(obj, null, 2), "config.json");
print(Object.keys(obj).length + " keys");
```

## Documentation

| Document | Contents |
|---|---|
| [**SCRIPTING.md**](SCRIPTING.md) | Scripting overview, how to use it, the full API, every command with its keys and behaviour, and tested samples (search and replace, regex, word count, aligning, column totals, to-do lists, …) |
| [User guide](docs/user-guide.md) | Screen layout, editing, blocks, search, files and the explorer, windows, macros, mouse, printing, terminal tips |
| [Script workspace](docs/script-workspace.md) | Tutorial: writing transforms that clean up or convert files |
| [Scripting reference](docs/scripting.md) | The JavaScript API, `init.js`, key bindings, hooks, examples |
| [Configuration](docs/configuration.md) | Settings, config files, colours and themes, command-line options |
| [Command reference](docs/commands.md) | Every command with its keys in both layouts (generated) |
| [Development](docs/development.md) | Building, testing, architecture, adding commands, making releases |
| [CHANGELOG.md](CHANGELOG.md) | What changed in each release |

## Requirements

- Go 1.24 or newer to build. The module asks for a newer toolchain, which Go downloads automatically.
- Any modern terminal: xterm, GNOME Terminal, iTerm2, Windows Terminal, kitty, and so on.
- Builds for Linux, macOS, Windows and FreeBSD: `make release`.

Colours come from the fixed 256-colour palette, so the classic look isn't
changed by your terminal's colour scheme.

## Contributing

Bug reports, ideas, scripts and pull requests are welcome. Please read
[CONTRIBUTING.md](CONTRIBUTING.md) first, and note that everyone taking part
is expected to follow the [Code of Conduct](CODE_OF_CONDUCT.md). Report
security problems privately, as described in [SECURITY.md](SECURITY.md).

## Licence

Copyright 2026 Colin Meeks.

KooperEdit is open source under the [Apache License 2.0](LICENSE). The
release binaries include third-party modules under their own permissive
licences; see [NOTICE](NOTICE) and
[THIRD_PARTY_LICENSES.md](THIRD_PARTY_LICENSES.md).

QEdit and SemWare are trademarks of their respective owners. KooperEdit is an
independent project inspired by QEdit and is not affiliated with or endorsed
by SemWare.
