# Development

## Building and testing

You need Go 1.24 or newer. `go.mod` asks for a newer toolchain, which Go
downloads automatically. Run `make help` for every target.

| Target | What it does |
|---|---|
| `make` / `make build` | Build `bin/ke`, stamping the build date (the version comes from `internal/editor/version.go`) |
| `make run ARGS="file.txt"` | Build and run |
| `make debug` | Build with debug symbols and the race detector |
| `make test` / `make test-race` | Run the tests |
| `make cover` | Coverage summary, plus `coverage.html` |
| `make check` | Format check, `go vet` and the tests, as CI should run them |
| `make fmt` / `make lint` | `gofmt`; `golangci-lint` or `staticcheck` if installed, otherwise `go vet` |
| `make docs` | Regenerate `docs/commands.md`, the command tables in `SCRIPTING.md`, `CHANGELOG.md` and `THIRD_PARTY_LICENSES.md` |
| `make licenses` | Regenerate just `THIRD_PARTY_LICENSES.md` (run it after changing dependencies) |
| `make version` | Print the version that will be built |
| `make release` | Cross-compile into `dist/` for Linux, macOS, Windows and FreeBSD |
| `make package` | `make release`, then archives, `SHA256SUMS` and `RELEASE_NOTES.md` in `dist/` (what GitHub releases publish) |
| `make install` / `make uninstall` | Install to `$(PREFIX)/bin` (default `/usr/local`) |
| `make clean` | Remove build output |

`docs/commands.md`, the command tables in `SCRIPTING.md`, `CHANGELOG.md` and
`THIRD_PARTY_LICENSES.md` are generated. Tests (and CI) fail if they don't
match the code, so run `make docs` after adding or rebinding commands,
changing release notes or changing dependencies. Every Go file must start
with the licence header (see [CONTRIBUTING.md](../CONTRIBUTING.md#code-style)).

## Layout

```
cmd/ke/main.go              command line, start-up order, screen setup
internal/editor/
  buffer.go      text storage ([][]rune lines), Insert/Delete primitives, undo/redo
  editor.go      Editor, Window, options, layout, event loop, key dispatch, typing
  keys.go        key event -> name ("Ctrl-K", "Alt-X"), user key spec normalisation
  keymap.go      QEdit key layout, menus, help screen, help sections
  selection.go   Shift/mouse selections, VS Code key layout, VS Code style commands
  commands.go    most named commands (movement, editing, files, windows, misc)
  block.go       block marking and operations, scrap buffer
  search.go      find / replace / incremental search
  mouse.go       mouse handling, bracketed paste, context menu, popup menus
  browser.go     file explorer, file-name prompts
  ui.go          prompts, questions, pick lists, text viewer, pull-down menus
  render.go      drawing windows, status lines, line numbers, boxes
  theme.go       colours and the fixed palette
  macro.go       keyboard macro record/playback, synthetic key events
  script.go      JavaScript runtime and the `editor` API
  workspace.go   the script workspace (layout, output pane, running, examples)
  settings.go    settings.json
  reference.go   generated command reference
```

## How it fits together

**Buffers.** A `Buffer` is a slice of rune slices. Every change goes through
`Buffer.Insert(pos, text)` and `Buffer.Delete(from, to)`, which record undo
operations. Edits are grouped with `BeginGroup`/`EndGroup`. Groups nest, so a
script that calls many editor functions is still one undo step. Consecutive
typing merges into one group. Read-only buffers, such as the workspace output
pane, refuse edits unless the editor sets `internal`.

**Commands.** Each action is a named `Command`, registered with `e.addCmd(name,
description, fn)`. Keys, menus, macros, the command palette and
`editor.exec()` all refer to commands by name.

**Key maps.** `Editor.keymap` maps normalised key names, such as `"Ctrl-K B"`,
to a `Binding`, which is either a command name or a Go function (used for
script bindings). `SetKeymap` rebuilds the map from the chosen layout
(`defaultKeys` or `vscodeKeys`), adds `commonKeys`, then replays the script
bindings.

**Dispatch.** `HandleKey` turns events into key names. It handles prefixes
(`Ctrl-K`, `Ctrl-Q`, `Ctrl-O`), literal mode, key hooks, macros, the
workspace keys (`wsKeys`) and the keymap, and falls back to typing. `dispatch`
adds the selection rules: in the VS Code layout, Backspace, Delete, Enter and
Paste replace the selection, and plain movement clears it.

**Rendering.** `drawAll` redraws everything each time: the windows (each with
its own status line, gutter and text), the workspace divider, and then the
*overlays*. Each window has a screen rectangle (`X`, `Wd`, `Y`, `H`) set by
`layout()`. Horizontal splits stack windows vertically. The workspace uses a
fixed three-pane layout.

**Modal UI.** Prompts, menus, pick lists, the file explorer and the context
menu each run their own small event loop. They push a draw function onto
`e.overlays` and pop it when done, so dialogs stack naturally. All loops read
input through `nextEvent()`, which:

- serves macro playback;
- handles terminal resizes;
- records keys for macros;
- pauses the script watchdog while waiting for input.

**Macros** are recorded as raw key events and replayed through `HandleKey`, so
they also drive prompts and menus.

**Scripting.** `Script` owns one goja runtime. `install()` builds the `editor`
object. Each entry point (key or menu function, `Eval`, `RunFile`, a workspace
run) is wrapped in `guard()`, which starts a timer that calls
`Runtime.Interrupt` after `scriptTimeout` seconds. Workspace runs make the
document pane the active window while they run, so the whole API applies to
the document. They also wrap the source in `{ … }`, so top-level `const` and
`let` don't clash between runs.

## Testing

The tests drive a real `Editor` on `tcell.SimulationScreen`:

- `keys(e, "Alt-L", "Down", "text:hello")` sends keys;
- `s.InjectKey(...)` queues keys for modal loops such as prompts and menus;
- `HandleMouse(tcell.NewEventMouse(...))` simulates the mouse;
- `s.GetContents()` inspects the screen.

Each test gets its own temporary config folder through `KOOPEREDIT_HOME`.

```go
func TestSomething(t *testing.T) {
	e, s := newTestEditor(t, "line one\nline two\n")
	keys(e, "Down", "Alt-L", "Alt-G")
	if text(e) != "line one" { t.Fatal(text(e)) }
	_ = s
}
```

`TestWorkspaceExamplesRun` runs every built-in workspace example against
sample input. `TestRunTwiceAndDocSnippets` checks the code shown in the docs.

Note: don't name a Go file `*_js.go` or `*_js_test.go`. Go treats the `_js`
suffix as a build constraint for the `js` platform, and silently skips the
file.

## Versions and releases

The version lives in one place, `internal/editor/version.go`:

- `Version` is the release number (`MAJOR.MINOR.PATCH`, [semantic
  versioning](https://semver.org)).
- `Releases` lists every release, newest first, with its name, date and
  notes. **Help → What's new** shows these notes, and a test checks that
  `Releases[0]` matches `Version`.

The release number appears on the opening screen, on the help screen, in
**Help → About**, in `ke --version`, and to scripts as `editor.version()`.
The git commit is taken from the build information Go records (`go build`
inside the repository), and `make` stamps the build date with `-ldflags`.

### Publishing a release on GitHub

Releases are built and published by GitHub Actions
(`.github/workflows/release.yml`) when a version tag is pushed:

1. Change `Version` and add a new entry at the top of `Releases`; its notes
   become the release description.
2. Update the version mentioned in `README.md` (a test checks it).
3. Run `make docs` and `make check`, and commit.
4. Tag and push:

   ```sh
   git push
   git tag -a v1.0.1 -m "KooperEdit 1.0.1"
   git push origin v1.0.1
   ```

The workflow checks that the tag matches `Version` (it stops if not), runs
`make check`, then `make package`, and creates the release with:

- `ke-VERSION-OS-ARCH.tar.gz` for Linux (amd64, arm64), macOS (amd64,
  arm64) and FreeBSD, and `ke-VERSION-windows-amd64.zip`, each holding `ke`,
  `README.md` and `SCRIPTING.md`;
- `SHA256SUMS`, to check the downloads with `sha256sum -c SHA256SUMS`
  (`shasum -a 256 -c` on macOS).

Watch it under the repository's **Actions** tab, or with `gh run watch`. If
it fails, fix the problem, delete the tag (`git push --delete origin v1.0.1`
and `git tag -d v1.0.1`) and tag again.

`make package` builds the same files locally into `dist/`, and
`make release-notes` writes just `dist/RELEASE_NOTES.md`.

## Adding a command

1. Register it, usually in `registerCommands` (`commands.go`) or a related file:

   ```go
   e.addCmd("TrimTrailing", "Trim trailing whitespace", func(e *Editor) {
   	b := e.Buf()
   	e.edit("", func() {
   		for i := 0; i < b.LineCount(); i++ {
   			b.ReplaceLine(i, strings.TrimRight(string(b.Line(i)), " \t"))
   		}
   	})
   })
   ```

   Use `e.edit` for changes, so they become one undo step and read-only
   buffers are respected.
2. Bind it in `defaultKeys` (QEdit), `vscodeKeys` (VS Code) or `commonKeys`
   (both).
3. Add it to a menu in `buildMenus`, and to a section of `helpSections`.
4. Run `make docs` and `make check`.
