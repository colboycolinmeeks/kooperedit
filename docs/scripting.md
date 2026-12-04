# Scripting reference

> New to scripting? Start with [SCRIPTING.md](../SCRIPTING.md), which has an
> overview, the list of commands and many ready-to-use samples.

KooperEdit embeds a JavaScript engine ([goja](https://github.com/dop251/goja))
with an `editor` object that can read and change text, run commands, bind keys,
add menu items and show prompts. Scripts can run in four ways:

| Where | How |
|---|---|
| **Startup** | `~/.config/kooperedit/init.js`, then every `~/.config/kooperedit/scripts/*.js` in name order. **Script → Edit init.js** creates a commented sample; **Script → Reload startup scripts** re-runs them |
| **Script workspace** | Write a script beside a document and press F5. See the [workspace guide](script-workspace.md) |
| **One-off** | **Script → Evaluate JavaScript** (`Ctrl-K J`) runs one line. **Script → Run JavaScript file** runs a file. `ke -s file.js` runs a file at startup |
| **Keys, menus, hooks** | Functions given to `bindKey`, `addCommand`, `addMenuItem` and `on` run when triggered |

All scripts share **one runtime**, so functions and variables defined in
`init.js` are available everywhere.

- [Language](#language)
- [Conventions](#conventions)
- [Text](#text)
- [Cursor](#cursor)
- [Blocks and the scrap buffer](#blocks-and-the-scrap-buffer)
- [Commands and keys](#commands-and-keys)
- [Menus](#menus)
- [Events](#events)
- [User interface](#user-interface)
- [Output](#output)
- [Files and the system](#files-and-the-system)
- [Options and colours](#options-and-colours)
- [About the editor](#about-the-editor)
- [Globals](#globals)
- [Undo and safety](#undo-and-safety)
- [Recipes](#recipes)

## Language

The engine supports ECMAScript 5.1 and most of ES2015–ES2022:

- `let`/`const`, arrow functions, classes, template literals, destructuring;
- spread and rest, default parameters, `for…of`;
- `Map`, `Set`, `Symbol`, iterators and generators;
- optional chaining `?.` and nullish coalescing `??`;
- `Object.entries` and `Object.fromEntries`, `String.prototype.padStart`,
  `matchAll`, `replaceAll`;
- regular expressions with lookbehind and named groups;
- `JSON`, `Math`, `Date`.

It does **not** have modules (`import`/`require`), `setTimeout`/timers,
`fetch`, or the browser and Node.js APIs. Use `load(path)` to share code
between files, and the `editor` functions to work with files and processes.

## Conventions

- **Line and column numbers are 1-based**, matching the status line.
- **The current document** is the file in the active window. In the script
  workspace it is the document pane, while the script runs.
- **Errors:** functions throw a JavaScript `Error` for invalid arguments, such
  as a line number out of range. Catch it with `try … catch`.
- **Key names:** these use the form `Ctrl-K B`, `Alt-X`, `F5`, `Shift-Tab`,
  `Ctrl-PgUp`, `Ctrl-/`.
  - Case doesn't matter, and `+` works as well as `-` (`ctrl+k b`).
  - `^Q F` means `Ctrl-Q F`.
  - In a two-key sequence, `Ctrl-K Ctrl-B` is the same as `Ctrl-K B`.

## Text

| Function | Description |
|---|---|
| `editor.text()` | The whole document as a string, lines joined with `\n`, no final newline |
| `editor.setText(s)` | Replace the whole document |
| `editor.lines()` | Array of all lines |
| `editor.setLines(array)` | Replace the document with these lines |
| `editor.line([n])` | Line `n`, or the cursor line |
| `editor.setLine(n, s)` | Replace line `n` |
| `editor.insertLine(n, s)` | Insert `s` as a new line before line `n`; past the end, it is appended |
| `editor.deleteLine(n)` | Delete line `n` |
| `editor.lineCount()` | Number of lines |
| `editor.insert(s)` | Insert at the cursor and move after it. `s` may contain `\n` |
| `editor.wordAtCursor()` | The word under the cursor (letters, digits, `_`), or `""` |
| `editor.newDocument(text[, name])` | Create a new unsaved document with `text` and show it in the current window. A relative `name` goes in the current file's folder. The previous document stays loaded |

```js
// Remove trailing whitespace
editor.setLines(editor.lines().map(l => l.trimEnd()));
```

## Cursor

| Function | Description |
|---|---|
| `editor.cursor()` | `{line, col, column}`. `col` is the character position; `column` is the screen column with tabs expanded |
| `editor.goto(line[, col])` | Move the cursor (`col` defaults to 1) |

## Blocks and the scrap buffer

| Function | Description |
|---|---|
| `editor.block()` | The marked block or selection: `{type, text, file, start:{line,col}, end:{line,col}}`, or `null`. `type` is `"char"`, `"line"` or `"column"`. A char block's end is inclusive. Column-block columns are screen columns. Line-block text ends with `\n` |
| `editor.markBlock(type, l1, c1, l2, c2)` | Mark a block in the current document |
| `editor.unmarkBlock()` | Remove the block |
| `editor.replaceBlock(textOrFn)` | Replace the block's text, or pass `fn(text) → newText`. A line block's text is passed without its final newline. A column block is processed line by line |
| `editor.scrap()` | Contents of the scrap (clipboard) buffer |
| `editor.setScrap(s)` | Set the scrap buffer |

```js
// Upper-case the selection
editor.replaceBlock(t => t.toUpperCase());
```

## Commands and keys

Every editor action is a named **command**. The full list is in
[commands.md](commands.md), and the editor shows it in **Misc → List commands**.

| Function | Description |
|---|---|
| `editor.exec(name)` | Run a command, e.g. `editor.exec("WrapPara")`. Returns `false` if the command doesn't exist |
| `editor.commands()` | Array of all command names |
| `editor.keys(array)` | Replay keys as if typed, e.g. `editor.keys(["Home", "#", " ", "Down"])` |
| `editor.bindKey(key, fnOrCommand)` | Bind a key to a function or a command name. This also overrides a built-in key |
| `editor.unbindKey(key)` | Remove a binding |
| `editor.addCommand(name, description, fn)` | Define a new command. It can then be bound, put on menus, run by name, or used in macros |
| `editor.keymap([name])` | Get the key layout (`"qedit"` / `"vscode"`), or switch it |

Bindings made with `bindKey` survive switching between key layouts.

```js
editor.bindKey("Alt-T", () => editor.insert(new Date().toISOString().slice(0, 10)));
editor.bindKey("Ctrl-K Z", "ZoomWindow");
editor.addCommand("DupWord", "Duplicate the word at the cursor", function () {
  const w = editor.wordAtCursor();
  if (w) editor.insert(w);
});
```

## Menus

| Function | Description |
|---|---|
| `editor.addMenuItem(menu, label, fnOrCommand)` | Add an item to a menu by its title (`"File"`, `"Block"`, `"Script"`, …). A new title creates a new menu on the menu bar. `&` in the label marks the hotkey letter, e.g. `"&Tidy"` |

When the item runs a command, the menu shows that command's key.

## Events

`editor.on(event, fn)` registers a handler:

| Event | Called with | Notes |
|---|---|---|
| `"open"` | file name | After a file is loaded |
| `"save"` | file name | After a successful save |
| `"key"` | key name, such as `"Alt-X"` or `"a"` | Before the key is handled. Return `true` to swallow the key |

```js
// Makefiles need real tabs
editor.on("open", name => {
  editor.option("expandTabs", !/(^|\/)(GNU)?[Mm]akefile$|\.mk$/.test(name));
});

// Note each save on the status line
editor.on("save", name => editor.message("Saved " + name + " at " + new Date().toLocaleTimeString()));
```

## User interface

These show the editor's own dialogs and wait for the user.

| Function | Returns |
|---|---|
| `editor.message(s)` / `editor.error(s)` | Show `s` on the status line (`error` also beeps) |
| `editor.prompt(title[, default])` | The text typed, or `null` if cancelled with Esc. Each title has its own history (↑/↓) |
| `editor.ask(message, chars)` | The key pressed from `chars` (upper case), or `null`. `editor.ask("Overwrite, Append? ", "OA")` |
| `editor.yesno(message)` | `true`, `false`, or `null` for Esc |
| `editor.pick(title, items)` | Index of the chosen item, or `-1` |
| `editor.showText(title, linesOrString)` | Scrollable read-only viewer. Text in `{braces}` is highlighted |
| `editor.redraw()` | Redraw the screen now, e.g. during a long job |

## Output

| Function | Description |
|---|---|
| `print(...)` | In the script workspace, write a line to the output pane; elsewhere, show it on the status line. Arguments are joined with spaces, and plain objects and arrays are shown as JSON |
| `console.log`, `console.info`, `console.warn`, `console.error` | The same as `print` |
| `editor.print(...)` | The same as `print` |
| `editor.clearOutput()` | Clear the output pane |
| `editor.inWorkspace()` | `true` while the script workspace is open |

## Files and the system

| Function | Description |
|---|---|
| `editor.filename()` | Full path of the current document (`""` if unnamed) |
| `editor.modified()` | Whether it has unsaved changes |
| `editor.files()` | Paths of all loaded files |
| `editor.open(path)` | Load or switch to a file (`~` is expanded) |
| `editor.save()` | Save the current document. Returns `true` on success |
| `editor.readFile(path)` / `editor.writeFile(path, s)` | Read or write any file |
| `editor.shell(command[, input])` | Run `command` with `sh -c`, passing `input` on stdin. Returns stdout and stderr combined. Throws if the command fails and prints nothing |

```js
// Sort the selection with the system sort, numerically
editor.replaceBlock(t => editor.shell("sort -n", t).trimEnd());
```

## Options and colours

`editor.option(name[, value])` gets or sets an option. Names are
case-insensitive:

| Option | Type | Default |
|---|---|---|
| `insert` | bool | `true` |
| `autoIndent` | bool | `true` |
| `wordWrap` | bool | `false` |
| `rightMargin`, `leftMargin` | number | `72`, `0` |
| `tabWidth` | number | `8` |
| `expandTabs` | bool | `true` |
| `lineNumbers` | bool | `true` |
| `mouse` | bool | `true` |
| `showEOF` | bool | `true` |
| `backups` | bool | `false` |
| `escMenu` | bool | `true` |
| `scriptTimeout` | seconds | `30` (`0` = no limit) |
| `printCommand` | string | `"lpr"` |

`editor.setColor(element, fg, bg[, bold])` changes a colour, and
`editor.themeElements()` lists the elements. Colours and elements are
described in [configuration.md](configuration.md#colours).

## About the editor

`editor.version()` returns the version information as an object:

| Field | Example |
|---|---|
| `version` | `"1.0.0"` |
| `name` | `"First Release"` |
| `date` | `"2026-12-04"` (release date) |
| `commit` | `"eb7ebfae86fc"`, or `""` if unknown |
| `built` | Build date, or `""` |
| `go` | `"go1.26.0"` |
| `platform` | `"linux/amd64"` |

```js
const v = editor.version();
editor.message(`KooperEdit ${v.version} (${v.name})`);
```

## Globals

| Name | Description |
|---|---|
| `editor` | The API above |
| `print(...)`, `console` | Output |
| `load(path)` | Run another script file. Relative paths are resolved against the config folder, so `load("lib/csv.js")` loads `~/.config/kooperedit/lib/csv.js` |

## Undo and safety

- **Undo:** everything a script does in one go is **one undo step** in the
  document it changed. This covers a key or menu function, a command defined
  with `addCommand`, an `Evaluate JavaScript` line, and a workspace run.
- **Runaway scripts:** a script that runs longer than `scriptTimeout` seconds
  is stopped, and the editor keeps working. Time spent waiting in prompts
  doesn't count.
- **Errors:** errors in key or menu functions show on the status line, and
  errors in workspace runs show in the output pane.
- **Scripts run as you:** `shell`, `readFile` and `writeFile` can do anything
  you can, so only run scripts you trust.

## Recipes

**Wrap the selection in quotes:**

```js
editor.addCommand("Quote", "Wrap selection in double quotes", () =>
  editor.replaceBlock(t => '"' + t + '"'));
editor.bindKey("Alt-'", "Quote");
```

**Insert a template:**

```js
editor.addMenuItem("Text", "Insert &licence header", () => {
  editor.goto(1, 1);
  editor.insert("// Copyright (c) " + new Date().getFullYear() + " Me\n\n");
});
```

**Pick from a list:**

```js
editor.bindKey("Ctrl-K 8", () => {
  const snippets = ["TODO: ", "FIXME: ", "NOTE: "];
  const i = editor.pick("Insert", snippets);
  if (i >= 0) editor.insert(snippets[i]);
});
```

**Count words in the selection or file:**

```js
editor.addCommand("WordCount", "Count words", () => {
  const b = editor.block();
  const n = (b ? b.text : editor.text()).split(/\s+/).filter(Boolean).length;
  editor.message(n + " words");
});
```

**Show a custom key only in certain files:**

```js
editor.on("key", k => {
  if (k === "F11" && editor.filename().endsWith(".md")) {
    editor.exec("WrapPara");
    return true;   // handled
  }
  return false;
});
```
