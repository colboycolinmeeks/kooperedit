# Scripting KooperEdit with JavaScript

KooperEdit has a built-in JavaScript engine. Scripts can read and change the
text, run any editor command, add commands, keys and menu items, ask questions,
call other programs, and transform whole files. You can automate small chores
("count the words in the selection") or bigger jobs ("turn this CSV export into
JSON").

This guide is for **KooperEdit 1.0.0 ("First Release")**. Run `ke --version`,
or choose **Help → About**, to see which version you have; scripts can check
with `editor.version()`.

This file covers:

1. [Overview](#1-overview): where scripts run and the basic rules.
2. [How to use it](#2-how-to-use-it): the four ways to run a script.
3. [The `editor` API](#3-the-editor-api): every function scripts can call.
4. [Editor commands](#4-editor-commands): every command you can run with
   `editor.exec()`, with its keys in both layouts, which ones ask questions,
   which need a block, and how to combine them.
5. [Samples](#5-samples): ready-to-use scripts for search and replace, regular
   expressions, word counts, aligning text, totalling columns, to-do lists
   and more.

For an in-depth tutorial on transforming files, see
[docs/script-workspace.md](docs/script-workspace.md). The reference in
[docs/scripting.md](docs/scripting.md) covers the same API as section 3.

---

## 1. Overview

**The language.** Scripts are modern JavaScript (ES5.1 plus most of
ES2015–ES2022). That includes:

- `let`/`const`, arrow functions, template strings, classes (including
  `#private` fields), destructuring;
- spread, default parameters, `for…of`, generators;
- `Map`/`Set`, optional chaining `?.` and nullish coalescing `??`;
- `replaceAll`, `matchAll`, regex lookbehind and named groups;
- `JSON`, `Math`, `Date`.

There are **no** modules (`import`/`require`), timers (`setTimeout`), network
access or browser/Node.js APIs. The `editor` object provides file and process
access instead.

**One shared runtime.** Everything runs in a single JavaScript runtime, so a
function defined in your start-up script can be used by every later script.

**The current document.** API calls work on the file in the active window. In
the [script workspace](#the-script-workspace) that is the document pane.

**Numbers are 1-based.** Lines and columns count from 1, like the status line
(`L 1 C 1`).

**Undo.** A script's changes are undone together: whatever one key press, menu
choice or run of a script did, a single undo puts back.

**Safety:**

- A script that runs longer than 30 seconds (for example an endless loop) is
  stopped, and the editor carries on. Time spent waiting at a prompt doesn't
  count. Change the limit with `editor.option("scriptTimeout", seconds)`;
  `0` means no limit.
- Scripts run as you: `shell()`, `readFile()` and `writeFile()` can do
  anything you can, so only run scripts you trust.

## 2. How to use it

### Start-up scripts: `init.js`

`~/.config/kooperedit/init.js` runs every time the editor starts, followed by
any `~/.config/kooperedit/scripts/*.js` files in name order. This is where you
add your own commands, keys, menu items and settings.

- **Script → Edit init.js** opens it, creating a commented example the first
  time.
- **Script → Reload startup scripts** re-runs it after you've made changes.

```js
// ~/.config/kooperedit/init.js
editor.option("tabWidth", 4);
editor.bindKey("Alt-3", () => editor.insert(new Date().toISOString().slice(0, 10)));
```

### The script workspace

Press **Alt-Y** (or choose **Script → Workspace**). The screen splits into
three panes: your document on the left, a JavaScript file top right, and an
output pane bottom right.

- **F5** (or **Script → Run script**) runs the script against the document.
  On a Chromebook, hold **Search** and press the fifth top-row key for F5.
- `print()` writes to the output pane.
- If the script fails, the error is shown and the cursor jumps to the line
  that caused it.
- **Script → Examples** loads ready-made transforms.
- Alt-Y closes the workspace again.

This is the best place to write one-off scripts that clean up or convert a file.

### One-liners

**Script → Evaluate JavaScript** (`Ctrl-K J`) asks for one line of JavaScript
and runs it. The result appears on the status line:

```
editor.lines().filter(l => l.includes("TODO")).length
```

### Script files

**Script → Run JavaScript file** runs any `.js` file. `ke -s myscript.js
file.txt` loads `file.txt` and then runs the script. Inside a script,
`load("other.js")` runs another file; relative paths are resolved against the
config folder.

## 3. The `editor` API

Line and column numbers are 1-based. Functions throw an `Error` when given
bad arguments (a line number out of range, for example).

### Reading and changing text

| Function | Description |
|---|---|
| `editor.text()` | The whole document as one string (lines joined by `\n`) |
| `editor.setText(text)` | Replace the whole document |
| `editor.lines()` | The document as an array of lines |
| `editor.setLines(array)` | Replace the document with these lines |
| `editor.line([n])` | Line `n`, or the cursor line if `n` is left out |
| `editor.setLine(n, text)` | Replace line `n` |
| `editor.insertLine(n, text)` | Insert a new line before line `n` (after the last line if `n` is past the end) |
| `editor.deleteLine(n)` | Delete line `n` |
| `editor.lineCount()` | Number of lines |
| `editor.insert(text)` | Insert text at the cursor. The cursor moves past it, and `\n` starts new lines |
| `editor.wordAtCursor()` | The word under the cursor, or `""` |
| `editor.newDocument(text[, name])` | Open `text` as a new, unsaved document. The current one stays loaded |

### The cursor

| Function | Description |
|---|---|
| `editor.cursor()` | `{line, col, column}`. `col` counts characters; `column` is the screen column with tabs expanded |
| `editor.goto(line[, col])` | Move the cursor |

### Blocks (selections) and the scrap buffer

| Function | Description |
|---|---|
| `editor.block()` | The marked block or selection, or `null`: `{type, text, file, start: {line, col}, end: {line, col}}`. `type` is `"char"`, `"line"` or `"column"` |
| `editor.markBlock(type, line1, col1, line2, col2)` | Mark a block (the end is inclusive) |
| `editor.unmarkBlock()` | Remove the block |
| `editor.replaceBlock(textOrFunction)` | Replace the block. A function receives the block's text and returns the new text |
| `editor.scrap()` / `editor.setScrap(text)` | Read or set the scrap buffer (the clipboard) |

### Running commands and keys

| Function | Description |
|---|---|
| `editor.exec(name)` | Run an [editor command](#4-editor-commands), e.g. `editor.exec("WrapPara")`. Returns `false` if there is no such command |
| `editor.commands()` | Names of all commands, including ones scripts have added |
| `editor.keys(array)` | Replay keys as if typed: `editor.keys(["Home", "/", "/", " "])` |

### Customising the editor

| Function | Description |
|---|---|
| `editor.addCommand(name, description, fn)` | Create a new command. It can be bound to keys, put on menus, run by name and recorded in macros |
| `editor.bindKey(key, fnOrCommandName)` | Bind a key, e.g. `"Alt-2"`, `"Ctrl-K G"`, `"Shift-F2"`. This replaces a built-in binding |
| `editor.unbindKey(key)` | Remove a key binding |
| `editor.addMenuItem(menu, label, fnOrCommandName)` | Add a menu item. `menu` is a title such as `"Text"` or `"Script"`; a new title creates a new menu. `&` marks the hotkey: `"&Word count"` |
| `editor.on("open" \| "save" \| "key", fn)` | Event hooks. `open`/`save` receive the file name; `key` receives the key name and can return `true` to swallow the key |
| `editor.keymap([name])` | Get or set the key layout: `"qedit"` or `"vscode"` |
| `editor.option(name[, value])` | Get or set an option: `insert`, `autoIndent`, `wordWrap`, `rightMargin`, `leftMargin`, `tabWidth`, `expandTabs`, `lineNumbers`, `mouse`, `showEOF`, `backups`, `escMenu`, `scriptTimeout`, `printCommand` |
| `editor.setColor(element, fg, bg[, bold])` | Change a colour: `editor.setColor("block", "white", "green", true)`. Elements are listed by `editor.themeElements()` and in [docs/configuration.md](docs/configuration.md#colours) |

### Talking to the user

| Function | Returns |
|---|---|
| `editor.message(text)` | Shows text on the status line |
| `editor.error(text)` | Shows an error on the status line and beeps |
| `editor.prompt(title[, default])` | The text typed, or `null` if Esc was pressed |
| `editor.ask(message, letters)` | The key pressed from `letters` (upper case), or `null` |
| `editor.yesno(message)` | `true`, `false`, or `null` for Esc |
| `editor.pick(title, items)` | The index of the chosen item, or `-1` |
| `editor.showText(title, linesOrText)` | Shows a scrollable text window. Text inside `{braces}` is highlighted |
| `editor.redraw()` | Redraws the screen now |

### Output

| Function | Description |
|---|---|
| `print(...)` | In the script workspace, writes a line to the output pane; elsewhere, shows it on the status line. Objects and arrays are printed as JSON |
| `console.log(...)`, `console.info`, `console.warn`, `console.error`, `editor.print(...)` | The same as `print` |
| `editor.clearOutput()` | Clears the output pane |
| `editor.inWorkspace()` | `true` while the script workspace is open |

### Files and other programs

| Function | Description |
|---|---|
| `editor.filename()` | Full path of the current document |
| `editor.modified()` | `true` if it has unsaved changes |
| `editor.files()` | Paths of all loaded files |
| `editor.open(path)` | Open a file, or switch to it if it's already loaded |
| `editor.save()` | Save the current document; `true` on success |
| `editor.readFile(path)` / `editor.writeFile(path, text)` | Read or write any file |
| `editor.shell(command[, input])` | Run a shell command, passing `input` on stdin, and return its output |
| `load(path)` | Run another script file |

### About the editor

| Function | Returns |
|---|---|
| `editor.version()` | `{version, name, date, commit, built, go, platform}`, e.g. `{version: "1.0.0", name: "First Release", date: "2026-12-04", …}`. `commit` and `built` are `""` when unknown |

```js
const v = editor.version();
print(`Running KooperEdit ${v.version} (${v.name}) on ${v.platform}`);
if (Number(v.version.split(".")[0]) < 2) print("Version 1.x");
```

## 4. Editor commands

Every menu item and key runs a named command. KooperEdit 1.0.0 has more than
200 of them, counting the placemark and menu commands. A script can use any
command in four ways:

| To… | Use |
|---|---|
| Run it now | `editor.exec("WrapPara")`. Returns `true`, or `false` if there is no such command |
| Put it on a key | `editor.bindKey("Ctrl-K G", "GotoLine")` |
| Put it on a menu | `editor.addMenuItem("Text", "&Wrap paragraph", "WrapPara")` |
| List them all | `editor.commands()` returns every name, including commands scripts have added |

Command names are case-insensitive (`editor.exec("wrappara")` works). The
user can also run any command by name with **Macro → Run command**
(`Alt-F10` in the QEdit layout) or pick one from **Help → List commands**.

### How commands behave in scripts

Commands do exactly what they do when the user chooses them:

- **They work on the current document and cursor.** In the script workspace
  that is the document pane. Move first with `editor.goto(line, col)`.
- **They are undone with the script.** Every change a script makes, through
  commands or API calls, is one undo step.
- **Some show a prompt or a list** (see below). The script waits for the
  user's answer. To do the same job without asking, use the API in section 3,
  e.g. `editor.goto(120)` instead of `editor.exec("GotoLine")`.
- **Errors appear on the status line**, not as exceptions. `CopyBlock` with no
  block marked shows *No block marked*, and the script carries on. Check
  first with `editor.block()`.
- **Toggles flip a setting.** `ToggleWordWrap` turns word wrap on if it was
  off, and off if it was on. To set a value, use
  `editor.option("wordWrap", true)`.

### Commands that ask the user something

| Kind | Commands |
|---|---|
| Ask for text | `Find`, `QuickFind`, `FindReplace`, `QuickReplace`, `GotoLine`, `GotoColumn`, `EditFile`, `SaveAs` (and `SaveFile` for an unnamed file), `ChangeFilename`, `InsertFile`, `WriteBlock`, `ReadBlock`, `FillBlock`, `SetRightMargin`, `SetLeftMargin`, `SetTabWidth`, `PrintSetup`, `MacroRepeat`, `SaveMacros`, `LoadMacros`, `ExecCommand`, `EvalJS`, `RunScript`, `DosCommand`, `WorkspaceNewScript` |
| Show a list or browser | `QuickOpen`, `ListFiles`, `ListCommands`, `ListMacros`, `AsciiChart`, `WorkspaceExamples`, `WorkspaceOpenScript` |
| Ask yes / no | `QuitFile`, `Exit` and `SaveAllAndExit` when files have unsaved changes |
| Show a window until Esc | `Help`, `WhatsNew`, `About`, `Settings` |
| Open a menu | `MainMenu`, `EscMenu`, `EscClear` (when nothing is selected), and one `Menu<Title>` command per menu: `MenuFile`, `MenuBlock`, `MenuText`, `MenuSearch`, `MenuWindow`, `MenuMacro`, `MenuScript`, `MenuPrint`, `MenuMisc`, `MenuQuit`, `MenuHelp` |
| Wait for a key | `Literal` (the next key is inserted as a character), `IncrementalSearch` |
| Leave the editor screen | `Shell`, `ShowEntryScreen` |

### Commands that need a block

These show *No block marked* unless a block is marked (with `MarkLine`,
`MarkCharacter`, `MarkColumn`, `editor.markBlock()`, or a selection):
`CopyBlock`, `MoveBlock`, `DeleteBlock`, `FillBlock`, `SortBlock`,
`SortBlockDesc`, `GotoBlockBeg`, `GotoBlockEnd`, `PrintBlock`.

These use the block when there is one, and otherwise something sensible:

| Command | Without a block, works on |
|---|---|
| `Copy`, `Cut` | the cursor line |
| `ShiftLeft`, `ShiftRight`, `ShiftLeftTab`, `ShiftRightTab`, `Outdent` | the cursor line |
| `UpperCase`, `LowerCase`, `FlipCase` | the word at the cursor |
| `ToggleComment`, `MoveLineUp`, `MoveLineDown`, `CopyLineUp`, `CopyLineDown` | the cursor line |
| `WriteBlock` | the whole file |

### Combining commands

```js
// Sort the whole file, then put the cursor back at the top
editor.exec("MarkAll");       // the whole file as a line block
editor.exec("SortBlock");     // case-insensitive, ascending
editor.exec("UnmarkBlock");
editor.goto(1);

// Re-wrap every paragraph to 60 columns
editor.option("rightMargin", 60);
editor.goto(1);
while (editor.cursor().line < editor.lineCount()) {
  const before = editor.cursor().line;
  editor.exec("WrapPara");    // wraps one paragraph and moves past it
  if (editor.cursor().line === before) editor.exec("CursorDown");
}

// Upper-case lines 3 to 5
editor.markBlock("line", 3, 1, 5, 1);
editor.exec("UpperCase");
editor.exec("UnmarkBlock");
```

### The full list

In the tables below, **QEdit keys** and **VS Code keys** are the default keys
in each [keyboard layout](docs/user-guide.md#keyboard-layouts); `–` means the
command has no key in that layout (bind one with `editor.bindKey`). Keys you
or your scripts have changed are not shown. The same list, generated from the
editor itself, is in [docs/commands.md](docs/commands.md).

<!-- BEGIN GENERATED COMMAND LIST (make docs) -->

#### Cursor Movement

| Command | What it does | QEdit keys | VS Code keys |
|---|---|---|---|
| `CursorUp` | Cursor up one line | `Ctrl-E`, `Up` | `Up` |
| `CursorDown` | Cursor down one line | `Ctrl-X`, `Down` | `Down` |
| `CursorLeft` | Cursor left | `Ctrl-S`, `Left` | – |
| `CursorRight` | Cursor right | `Ctrl-D`, `Right` | – |
| `WordLeft` | Cursor to previous word | `Ctrl-A`, `Ctrl-Left` | `Ctrl-Left` |
| `WordRight` | Cursor to next word | `Ctrl-F`, `Ctrl-Right` | `Ctrl-Right` |
| `BegLine` | Cursor to beginning of line | `Home`, `Ctrl-Q S` | – |
| `EndLine` | Cursor to end of line | `End`, `Ctrl-Q D` | `End` |
| `PageUp` | Page up | `Ctrl-R`, `PgUp` | `PgUp` |
| `PageDown` | Page down | `Ctrl-C`, `PgDn` | `PgDn` |
| `BegFile` | Cursor to beginning of file | `Ctrl-PgUp`, `Ctrl-Q R` | `Ctrl-Home` |
| `EndFile` | Cursor to end of file | `Ctrl-PgDn`, `Ctrl-Q C` | `Ctrl-End` |
| `TopOfScreen` | Cursor to top of window | `Ctrl-Home`, `Ctrl-Q E` | – |
| `BottomOfScreen` | Cursor to bottom of window | `Ctrl-End`, `Ctrl-Q X` | – |
| `ScrollUp` | Scroll text down one line | `Ctrl-W`, `Ctrl-Up` | `Ctrl-Up` |
| `ScrollDown` | Scroll text up one line | `Ctrl-Z`, `Ctrl-Down` | `Ctrl-Down` |
| `GotoLine` | Go to line number | `Ctrl-J`, `Ctrl-Q I` | `Ctrl-G` |
| `PrevPosition` | Return to previous position | `Ctrl-Q P` | – |
| `MatchPairs` | Find matching bracket | `Ctrl-Q [`, `Ctrl-Q ]` | – |

#### Editing

| Command | What it does | QEdit keys | VS Code keys |
|---|---|---|---|
| `ToggleInsert` | Toggle insert/overwrite mode | `Ctrl-V`, `Ins` | `Ins` |
| `ToggleLineNumbers` | Show/hide line numbers | `F12`, `Ctrl-K N` | `F12` |
| `CReturn` | Enter: split line (insert) or next line | `Enter` | `Enter` |
| `Backspace` | Delete character left of cursor | `Backspace` | `Backspace` |
| `DelChar` | Delete character at cursor | `Ctrl-G`, `Del` | `Del` |
| `DelLine` | Delete cursor line | `Alt-D`, `Ctrl-Y` | – |
| `DelToEol` | Delete to end of line | `F6`, `Ctrl-Q Y` | – |
| `DelRtWord` | Delete word right | `Ctrl-T` | `Ctrl-Del` |
| `DelLtWord` | Delete word left | `Ctrl-Backspace` | `Alt-Backspace` |
| `AddLine` | Add a blank line after cursor line | `F2` | `Ctrl-Enter` |
| `SplitLine` | Split line at cursor (cursor stays) | `Alt-S`, `Ctrl-N` | – |
| `JoinLine` | Join next line to end of cursor line | `Alt-J` | – |
| `DupLine` | Duplicate cursor line | `F4` | – |
| `UnKill` | Undelete last deleted text | `Ctrl-U` | – |
| `RestoreLine` | Restore cursor line to its original state | `Ctrl-Q L` | – |
| `Undo` | Undo last change | `Alt-Backspace`, `Ctrl-Q U` | `Ctrl-Z` |
| `Redo` | Redo last undone change | `Ctrl-Q O` | `Ctrl-Y` |
| `Literal` | Insert next key literally | `Ctrl-P` | – |
| `WrapPara` | Reformat paragraph to margins | `Alt-B`, `Ctrl-B` | – |
| `CenterLine` | Center line between margins | `Ctrl-O T` | – |
| `UpperCase` | Upper case block or word | `Ctrl-K U` | `Ctrl-K U` |
| `LowerCase` | Lower case block or word | `Ctrl-K L` | `Ctrl-K L` |
| `FlipCase` | Flip case of block or word | `Ctrl-K F` | – |
| `AsciiChart` | Show ASCII chart and insert a character | `Alt-1` | – |

#### Blocks

| Command | What it does | QEdit keys | VS Code keys |
|---|---|---|---|
| `MarkCharacter` | Mark character block | `Alt-A` | – |
| `MarkLine` | Mark line block | `Alt-L` | – |
| `MarkColumn` | Mark column block | `Alt-K` | – |
| `MarkBlockBegin` | Mark beginning of block | `Ctrl-K B` | – |
| `MarkBlockEnd` | Mark end of block | `Ctrl-K K` | – |
| `MarkWord` | Mark word at cursor | `Ctrl-K T` | – |
| `UnmarkBlock` | Unmark block | `Alt-U`, `Ctrl-K H` | – |
| `CopyBlock` | Copy block to cursor | `Alt-C`, `Ctrl-K C` | – |
| `MoveBlock` | Move block to cursor | `Alt-M`, `Ctrl-K V` | – |
| `DeleteBlock` | Delete block | `Alt-G`, `Ctrl-K Y` | – |
| `FillBlock` | Fill block with a character | `Alt-F` | – |
| `ShiftLeft` | Shift block (or line) left | `F7`, `Ctrl-K ,` | – |
| `ShiftRight` | Shift block (or line) right | `F8`, `Ctrl-K .` | – |
| `Copy` | Copy block (or line) to scrap buffer | `Ctrl-Ins` | `Ctrl-C`, `Ctrl-Ins` |
| `Cut` | Cut block (or line) to scrap buffer | `Shift-Del` | `Ctrl-X`, `Shift-Del` |
| `Paste` | Paste scrap buffer at cursor | `Shift-Ins` | `Ctrl-V`, `Shift-Ins` |
| `PasteOver` | Paste scrap buffer, overwriting text | `Ctrl-K Ins` | – |
| `WriteBlock` | Write block to a file | `Alt-W`, `Ctrl-K W` | – |
| `ReadBlock` | Read a file into the text as a block | `Alt-R`, `Ctrl-K R` | – |
| `GotoBlockBeg` | Cursor to beginning of block | `Ctrl-Q B` | – |
| `GotoBlockEnd` | Cursor to end of block | `Ctrl-Q K` | – |

#### Selection (Shift+movement, mouse drag)

| Command | What it does | QEdit keys | VS Code keys |
|---|---|---|---|
| `SelectLeft` | Extend selection left | `Shift-Left` | `Shift-Left` |
| `SelectRight` | Extend selection right | `Shift-Right` | `Shift-Right` |
| `SelectUp` | Extend selection up | `Shift-Up` | `Shift-Up` |
| `SelectDown` | Extend selection down | `Shift-Down` | `Shift-Down` |
| `SelectHome` | Extend selection to start of line | `Shift-Home` | `Shift-Home` |
| `SelectEnd` | Extend selection to end of line | `Shift-End` | `Shift-End` |
| `SelectWordLeft` | Extend selection a word left | `Ctrl-Shift-Left` | `Ctrl-Shift-Left` |
| `SelectWordRight` | Extend selection a word right | `Ctrl-Shift-Right` | `Ctrl-Shift-Right` |
| `SelectAll` | Select the whole file | – | `Ctrl-A` |
| `SelectLine` | Select the cursor line (repeat to extend) | – | `Ctrl-L` |
| `SelectWordNext` | Select word, or the next occurrence of the selection | – | `Ctrl-D` |
| `MoveLineUp` | Move line (or selected lines) up | `Alt-Up` | `Alt-Up` |
| `MoveLineDown` | Move line (or selected lines) down | `Alt-Down` | `Alt-Down` |
| `CopyLineUp` | Duplicate line (or selected lines) above | `Alt-Shift-Up` | `Alt-Shift-Up` |
| `CopyLineDown` | Duplicate line (or selected lines) below | `Alt-Shift-Down` | `Alt-Shift-Down` |
| `ToggleComment` | Comment/uncomment line or selected lines | `Ctrl-/` | `Ctrl-/`, `Ctrl-K C` |
| `IndentOrTab` | Indent selected lines, or Tab | – | `Tab` |
| `Outdent` | Outdent selected lines (or the cursor line) | – | `Shift-Tab` |

#### Search

| Command | What it does | QEdit keys | VS Code keys |
|---|---|---|---|
| `Find` | Find text | `Ctrl-Q F` | – |
| `QuickFind` | Find (case-insensitive, no options prompt) | – | `Ctrl-F` |
| `FindReplace` | Find and replace | `Ctrl-Q A` | – |
| `QuickReplace` | Replace (case-insensitive, asks at each match) | – | `Ctrl-R` |
| `RepeatFind` | Repeat last find/replace | `F3`, `Ctrl-L` | `F3` |
| `RepeatFindBack` | Find previous | – | `Shift-F3` |
| `IncrementalSearch` | Incremental search | `Alt-F3` | – |

#### Files

| Command | What it does | QEdit keys | VS Code keys |
|---|---|---|---|
| `EditFile` | Load a file for editing | `Alt-E` | `Ctrl-O` |
| `QuickOpen` | Open a file with the file explorer | – | `Ctrl-B`, `Ctrl-E`, `Ctrl-P` |
| `NewFile` | Create a new unnamed file | – | `Ctrl-N` |
| `NextFile` | Switch to next file | `Alt-N` | `Ctrl-PgDn` |
| `PrevFile` | Switch to previous file | `Alt-P` | `Ctrl-PgUp` |
| `ListFiles` | Pick from the list of loaded files | `Alt-0` | `Ctrl-K R` |
| `SaveFile` | Save current file | `F10`, `Ctrl-K S` | `Ctrl-S` |
| `SaveAs` | Save file under a new name | `Ctrl-K A` | – |
| `ChangeFilename` | Change the name of the current file | `Alt-O` | – |
| `SaveAndQuitFile` | Save file and remove it from the editor | `Ctrl-K D`, `Ctrl-K X` | – |
| `QuitFile` | Quit current file (asks to save if modified) | `Alt-Q`, `Ctrl-K Q` | `Ctrl-W`, `Ctrl-K W` |
| `Exit` | Exit editor (asks to save modified files) | `Alt-X` | `Ctrl-Q` |

#### Windows

| Command | What it does | QEdit keys | VS Code keys |
|---|---|---|---|
| `HorizontalWindow` | Split window horizontally | `Ctrl-O H` | `Ctrl-\` |
| `NextWindow` | Go to next window | `F11`, `Ctrl-O N` | `F6` |
| `PrevWindow` | Go to previous window | `Ctrl-O P` | `Shift-F6` |
| `ZoomWindow` | Zoom (toggle full screen) current window | `Ctrl-O Z` | `Ctrl-K Z` |
| `CloseWindow` | Close current window | `Ctrl-O C` | – |
| `OneWindow` | Close all other windows | `Ctrl-O O` | – |
| `GrowWindow` | Make current window bigger | `Ctrl-O G` | – |
| `ShrinkWindow` | Make current window smaller | `Ctrl-O S` | – |

#### Macros & Scripting

| Command | What it does | QEdit keys | VS Code keys |
|---|---|---|---|
| `MacroRecord` | Start/stop keyboard macro recording | `Ctrl-K M` | `Ctrl-K M` |
| `MacroPlay` | Play the scrap macro | `Ctrl-K P` | `Ctrl-K P` |
| `ScriptWorkspace` | Open/close the script workspace (document \| script \| output) | `Alt-Y` | `Alt-Y` |
| `WorkspaceRun` | Run the workspace script against the document | – | – |
| `WorkspaceExamples` | Load an example transform script | – | – |
| `EvalJS` | Evaluate a JavaScript expression | `Ctrl-K J` | `Ctrl-K J` |
| `RunScript` | Run a JavaScript file | – | – |
| `ExecCommand` | Run a command by name | `Alt-F10` | – |

#### Misc

| Command | What it does | QEdit keys | VS Code keys |
|---|---|---|---|
| `EscMenu` | Escape: open the pull down menus | `Escape` | – |
| `EscClear` | Clear the selection, or open the menus | – | `Escape` |
| `MainMenu` | Pull down menus | – | `F10` |
| `ListCommands` | List all commands and run one | – | `F1` |
| `ToggleKeymap` | Switch between QEdit and VS Code keys | – | – |
| `ToggleMouse` | Turn mouse support on/off | – | – |
| `Shell` | Shell to the operating system | `F9` | `F9`, `Ctrl-Space` |
| `DosCommand` | Execute an OS command | `Alt-F9` | – |
| `ShowEntryScreen` | Show the screen as it was when the editor started | `Alt-Z`, `Ctrl-O E` | – |
| `Settings` | Change editor settings | `Alt-V` | `Ctrl-K ,` |

#### Help

| Command | What it does | QEdit keys | VS Code keys |
|---|---|---|---|
| `Help` | Show help | `Alt-H`, `F1` | `Ctrl-K H` |
| `WhatsNew` | Show what's new in this version | – | – |
| `About` | Show the version and build information | – | – |

#### Other commands

| Command | What it does | QEdit keys | VS Code keys |
|---|---|---|---|
| `CharLeft` | Cursor left (wraps to previous line) | – | `Left` |
| `CharRight` | Cursor right (wraps to next line) | – | `Right` |
| `DelBegLine` | Delete to beginning of line | `Ctrl-Q Del` | – |
| `EditInitScript` | Open init.js for editing | – | – |
| `FormFeed` | Insert a form feed | – | – |
| `GotoColumn` | Go to column | `Ctrl-Q J` | – |
| `HomeKey` | Toggle between first non-blank and column 1 | – | `Home` |
| `InsertDate` | Insert the date | – | – |
| `InsertFile` | Insert a file at the cursor | – | – |
| `InsertLine` | Insert a blank line above cursor line | – | – |
| `InsertTime` | Insert the time | – | – |
| `ListMacros` | List keyboard macros | – | – |
| `LoadMacros` | Load keyboard macros from a file | – | – |
| `MacroRepeat` | Play the scrap macro N times | – | – |
| `MakeBotOfScreen` | Make cursor line bottom of window | – | – |
| `MakeCtrOfScreen` | Center cursor line in window | `Shift-F5`, `Ctrl-Q Z` | – |
| `MakeTopOfScreen` | Make cursor line top of window | `F5`, `Ctrl-Q T` | – |
| `MarkAll` | Mark the whole file as a line block | – | – |
| `MenuBlock` | Open the Block menu | – | `Alt-B` |
| `MenuFile` | Open the File menu | – | `Alt-F` |
| `MenuHelp` | Open the Help menu | – | `Alt-H` |
| `MenuMacro` | Open the Macro menu | – | `Alt-M` |
| `MenuMisc` | Open the Misc menu | – | `Alt-I` |
| `MenuPrint` | Open the Print menu | – | `Alt-P` |
| `MenuQuit` | Open the Quit menu | – | `Alt-Q` |
| `MenuScript` | Open the Script menu | – | `Alt-R` |
| `MenuSearch` | Open the Search menu | – | `Alt-S` |
| `MenuText` | Open the Text menu | – | `Alt-T` |
| `MenuWindow` | Open the Window menu | – | `Alt-W` |
| `PrintBlock` | Print the marked block | – | – |
| `PrintFile` | Print the file | – | – |
| `PrintSetup` | Set the print command | – | – |
| `ReloadScripts` | Reload init.js and scripts directory | – | – |
| `SaveAllAndExit` | Save all modified files and exit | – | – |
| `SaveAllFiles` | Save all modified files | – | `Ctrl-K S` |
| `SaveMacros` | Save keyboard macros to a file | – | – |
| `ScrollLeft` | Scroll view left | `Alt-Left` | – |
| `ScrollRight` | Scroll view right | `Alt-Right` | – |
| `SelectBegFile` | Extend selection to start of file | `Ctrl-Shift-Home` | `Ctrl-Shift-Home` |
| `SelectEndFile` | Extend selection to end of file | `Ctrl-Shift-End` | `Ctrl-Shift-End` |
| `SelectPageDown` | Extend selection a page down | `Shift-PgDn` | `Shift-PgDn` |
| `SelectPageUp` | Extend selection a page up | `Shift-PgUp` | `Shift-PgUp` |
| `SetLeftMargin` | Set left margin | `Ctrl-O L` | – |
| `SetRightMargin` | Set right margin | `Ctrl-O R` | – |
| `SetTabWidth` | Set tab width | `Ctrl-O I` | – |
| `ShiftLeftTab` | Shift block (or line) left one tab stop | `Shift-F7` | – |
| `ShiftRightTab` | Shift block (or line) right one tab stop | `Shift-F8` | `Ctrl-]` |
| `SortBlock` | Sort lines in block (ascending) | – | – |
| `SortBlockDesc` | Sort lines in block (descending) | – | – |
| `Tab` | Tab right (inserts spaces in insert mode) | `Tab` | – |
| `TabLeft` | Tab left | `Shift-Tab` | – |
| `ToggleIndent` | Toggle auto indent | `Ctrl-Q N` | – |
| `ToggleTabsExpand` | Toggle expanding tabs to spaces | `Alt-I` | – |
| `ToggleWordWrap` | Toggle word wrap | `Ctrl-Q W` | – |
| `UseQEditKeys` | Switch to the QEdit keyboard layout | – | – |
| `UseVSCodeKeys` | Switch to the VS Code keyboard layout | – | – |
| `WorkspaceClearOutput` | Clear the output pane | – | – |
| `WorkspaceNewScript` | Start a new workspace script | – | – |
| `WorkspaceOpenScript` | Open a script in the workspace | – | – |
| `WorkspaceSaveScript` | Save the workspace script | – | – |
| `SetMark0` … `SetMark9` | Set placemark 0–9 | `Ctrl-K 0` … `Ctrl-K 9` | – |
| `GotoMark0` … `GotoMark9` | Go to placemark 0–9 | `Ctrl-Q 0` … `Ctrl-Q 9` | – |

<!-- END GENERATED COMMAND LIST -->

## 5. Samples

Two kinds of sample follow:

- **Workspace scripts** run once against a document. Open the workspace with
  Alt-Y, paste the sample into the script pane, and press F5.
- **Start-up snippets** add a command, key or menu item. Put them in
  `~/.config/kooperedit/init.js` and use **Script → Reload startup scripts**.

Every sample here is run by the editor's test suite, so they are known to work.

### Search and replace (plain text)

*Workspace script.* Replaces every occurrence and reports how many there were.
Splitting and joining avoids any special characters in the search text being
treated as a pattern.

```js
const find = "fox";
const replaceWith = "cat";

const text = editor.text();
const count = text.split(find).length - 1;
editor.setText(text.split(find).join(replaceWith));
print(`Replaced ${count} occurrence(s) of "${find}" with "${replaceWith}"`);
```

### Search and replace, asking what to find

*Start-up snippet.* Adds **Text → Replace everywhere…** on `Alt-6`. It asks
for the text and its replacement, and matches case-insensitively. The search
text is escaped, so characters like `.` and `*` are matched literally.

```js
editor.addCommand("ReplaceEverywhere", "Replace text (case-insensitive)", () => {
  const find = editor.prompt("Replace everywhere - find:", "the");
  if (find === null || find === "") return;
  const replaceWith = editor.prompt("Replace with:", "THE");
  if (replaceWith === null) return;

  const escaped = find.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
  let count = 0;
  const result = editor.text().replace(new RegExp(escaped, "gi"), () => {
    count++;
    return replaceWith;        // a function, so "$" in the replacement is literal
  });
  editor.setText(result);
  editor.message(`${count} replacement(s)`);
});
editor.addMenuItem("Text", "Replace e&verywhere...", "ReplaceEverywhere");
editor.bindKey("Alt-6", "ReplaceEverywhere");
```

### Search and replace with a regular expression

*Workspace script.* Rewrites dates from `dd/mm/yyyy` to ISO `yyyy-mm-dd`.
`$1`, `$2` and `$3` refer to the parenthesised groups.

```js
const datePattern = /\b(\d{2})\/(\d{2})\/(\d{4})\b/g;

const text = editor.text();
const found = text.match(datePattern) || [];
editor.setText(text.replace(datePattern, "$3-$2-$1"));
print(`${found.length} date(s) converted:`, found);
```

### Regex replace with a function

*Workspace script.* When the replacement needs some logic, pass a function.
This one turns `snake_case` names into `camelCase`.

```js
const snake = /\b[a-z][a-z0-9]*(?:_[a-z0-9]+)+\b/g;

const changed = new Set();
editor.setText(editor.text().replace(snake, name => {
  const camel = name.replace(/_([a-z0-9])/g, (_, ch) => ch.toUpperCase());
  changed.add(`${name} -> ${camel}`);
  return camel;
}));
changed.forEach(c => print(c));
```

### Regex replace in the selection only

*Start-up snippet.* Collapses runs of spaces inside the marked block, or the
current line if nothing is marked. `Alt-7`.

```js
editor.addCommand("SqueezeSpaces", "Collapse repeated spaces in the block", () => {
  if (!editor.block()) editor.exec("MarkLine");     // fall back to the cursor line
  editor.replaceBlock(t => t.replace(/ {2,}/g, " "));
});
editor.bindKey("Alt-7", "SqueezeSpaces");
```

### Search and replace in every open file

*Start-up snippet.* Applies a regex replacement to all loaded files and reports
the count for each. Nothing is saved: check the changes, then save, for example
with **File → Save all**.

```js
editor.addCommand("ReplaceInAllFiles", "Regex replace in all open files", () => {
  const pattern = editor.prompt("Regex to find (all open files):", "\\bTODO\\b");
  if (pattern === null) return;
  const replaceWith = editor.prompt("Replace with:", "DONE");
  if (replaceWith === null) return;

  const re = new RegExp(pattern, "g");
  const start = editor.filename();
  const report = [];
  for (const file of editor.files()) {
    editor.open(file);
    const text = editor.text();
    const n = (text.match(re) || []).length;
    if (n > 0) {
      editor.setText(text.replace(re, replaceWith));
      report.push(`${n} in ${file}`);
    }
  }
  editor.open(start);
  editor.showText("Replace in all files", report.length ? report : ["No matches"]);
});
editor.addMenuItem("Search", "Replace in all &files...", "ReplaceInAllFiles");
```

### Word count

*Start-up snippet.* Counts words, lines and characters in the selection, or the
whole file if nothing is selected. `Alt-2`.

```js
editor.addCommand("WordCount", "Count words, lines and characters", () => {
  const block = editor.block();
  const text = block ? block.text : editor.text();
  const words = (text.match(/\S+/g) || []).length;
  const lines = text === "" ? 0 : text.replace(/\n$/, "").split("\n").length;
  editor.message(`${block ? "Selection" : "File"}: ${words} words, ${lines} lines, ${text.length} characters`);
});
editor.addMenuItem("Text", "Word &count", "WordCount");
editor.bindKey("Alt-2", "WordCount");
```

### Document statistics and word frequency

*Workspace script.* Reports on the document without changing it.

```js
const text = editor.text();
const words = text.toLowerCase().match(/[a-z']+/g) || [];
const freq = new Map();
for (const w of words) freq.set(w, (freq.get(w) || 0) + 1);

print("Lines:     ", editor.lineCount());
print("Words:     ", words.length);
print("Characters:", text.length);
print("Unique words:", freq.size);
print("Most common:");
[...freq.entries()]
  .sort((a, b) => b[1] - a[1])
  .slice(0, 5)
  .forEach(([word, n]) => print("  " + String(n).padStart(4) + "  " + word));
```

### Find matching lines (grep) into a new document

*Workspace script.* Copies every line that matches a pattern, with its line
number, into a new document. The original is left alone.

```js
const pattern = /fox|dog/i;

const hits = [];
editor.lines().forEach((line, i) => {
  if (pattern.test(line)) hits.push(`${i + 1}: ${line}`);
});
editor.newDocument(hits.join("\n"), "matches.txt");
print(`${hits.length} matching line(s)`);
```

### Remove duplicate lines

*Workspace script.* Keeps the first occurrence of each line, in the original
order.

```js
const seen = new Set();
const before = editor.lineCount();
editor.setLines(editor.lines().filter(line => !seen.has(line) && seen.add(line)));
print(`Removed ${before - editor.lineCount()} duplicate line(s)`);
```

### Sort lines by a number in a column

*Workspace script.* Sorts `name,score` style lines by the second field, highest
first. Lines without a number go to the end.

```js
const column = 2;          // 1-based field number
const separator = ",";

const value = line => {
  const n = parseFloat((line.split(separator)[column - 1] || "").trim());
  return isNaN(n) ? -Infinity : n;
};
editor.setLines(editor.lines().sort((a, b) => value(b) - value(a)));
```

### Trim trailing whitespace

*Start-up snippet.* A command that tidies the whole file, put on the Text menu.

```js
editor.addCommand("TrimTrailing", "Remove trailing spaces and tabs", () => {
  const lines = editor.lines();
  const trimmed = lines.map(l => l.replace(/[ \t]+$/, ""));
  const changed = trimmed.filter((l, i) => l !== lines[i]).length;
  if (changed) editor.setLines(trimmed);
  editor.message(`Trimmed ${changed} line(s)`);
});
editor.addMenuItem("Text", "Trim trailing whitespace", "TrimTrailing");
```

### Title Case the selection

*Start-up snippet.* `Alt-4`.

```js
editor.addCommand("TitleCase", "Title Case the block or current line", () => {
  if (!editor.block()) editor.exec("MarkLine");
  editor.replaceBlock(t => t.toLowerCase().replace(/\b[a-z]/g, c => c.toUpperCase()));
});
editor.bindKey("Alt-4", "TitleCase");
```

### Wrap the selection in a tag or quotes

*Start-up snippet.* Asks what to wrap the selected text in. Something like `b`
or `em` makes an HTML tag; anything else (`"`, `**`, …) goes on both sides.

```js
editor.addCommand("WrapSelection", "Wrap the block in a tag or quotes", () => {
  if (!editor.block()) { editor.error("Select some text first"); return; }
  const what = editor.prompt("Wrap in (tag name or characters):", "b");
  if (what === null || what === "") return;
  const isTag = /^[a-z][a-z0-9-]*$/i.test(what);
  editor.replaceBlock(t => isTag ? `<${what}>${t}</${what}>` : what + t + what);
});
editor.bindKey("Alt-'", "WrapSelection");
```

### Insert the date or time

*Start-up snippet.* `Alt-3` inserts today's date, and `Alt-5` offers a choice
of formats.

```js
const pad = n => String(n).padStart(2, "0");
const today = () => {
  const d = new Date();
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
};
editor.bindKey("Alt-3", () => editor.insert(today()));

editor.addCommand("InsertDateTimeChoice", "Insert date/time in a chosen format", () => {
  const d = new Date();
  const choices = [
    today(),
    `${pad(d.getDate())}/${pad(d.getMonth() + 1)}/${d.getFullYear()}`,
    `${pad(d.getHours())}:${pad(d.getMinutes())}`,
    d.toISOString(),
  ];
  const i = editor.pick("Insert", choices);
  if (i >= 0) editor.insert(choices[i]);
});
editor.bindKey("Alt-5", "InsertDateTimeChoice");
```

### Using built-in commands and keys

*Workspace script.* Scripts can drive the editor like a user. This comments
out the first three lines by replaying keys, then duplicates the cursor line
with a built-in command.

```js
editor.goto(1);
for (let i = 0; i < 3; i++) {
  editor.keys(["Home", "#", " ", "Down"]);   // type "# " at the start of each line
}
editor.goto(1);
editor.exec("DupLine");                      // any command from section 4
print("Now", editor.lineCount(), "lines");
```

### Per-file settings with hooks

*Start-up snippet.* Uses real tabs and a tab width of 8 in Makefiles and Go
files, and 4 spaces elsewhere.

```js
editor.on("open", name => {
  const realTabs = /(^|\/)(GNU)?[Mm]akefile$|\.(mk|go)$/.test(name);
  editor.option("expandTabs", !realTabs);
  editor.option("tabWidth", realTabs ? 8 : 4);
});
```

### Pipe the selection through another program

*Start-up snippet.* Runs the marked block (or the whole file) through any shell
command (`sort`, `tr a-z A-Z`, `column -t`, `jq .`, …).

```js
editor.addCommand("FilterThrough", "Pipe the block or file through a command", () => {
  const cmd = editor.prompt("Filter through command:", "sort");
  if (cmd === null || cmd === "") return;
  if (editor.block()) {
    editor.replaceBlock(t => editor.shell(cmd, t).replace(/\n$/, ""));
  } else {
    editor.setText(editor.shell(cmd, editor.text()).replace(/\n$/, ""));
  }
});
editor.addMenuItem("Block", "&Filter through command...", "FilterThrough");
```

### A pick list of snippets

*Start-up snippet.* Choose a piece of text from a list and insert it. `Alt-8`.

```js
const snippets = {
  "TODO comment": "// TODO: ",
  "Signature": "Kind regards,\nMe",
  "Lorem ipsum": "Lorem ipsum dolor sit amet, consectetur adipiscing elit.",
};
editor.bindKey("Alt-8", () => {
  const names = Object.keys(snippets);
  const i = editor.pick("Insert snippet", names);
  if (i >= 0) editor.insert(snippets[names[i]]);
});
```

### Align assignments on the `=` sign

*Workspace script.* Lines up the `=` signs in a block of settings or code, so

```
name = "ke"
version = 1
debug_level = 3
```

becomes

```
name        = "ke"
version     = 1
debug_level = 3
```

Lines without the separator are left alone. Change `sep` to `:` for YAML-ish
text.

```js
const sep = "=";

const lines = editor.lines();
const at = l => l.indexOf(sep);
const width = Math.max(0, ...lines.filter(l => at(l) > 0).map(l => l.slice(0, at(l)).trimEnd().length));
let aligned = 0;
editor.setLines(lines.map(l => {
  const i = at(l);
  if (i <= 0) return l;
  aligned++;
  return `${l.slice(0, i).trimEnd().padEnd(width)} ${sep} ${l.slice(i + sep.length).trim()}`;
}));
print(`Aligned ${aligned} line(s) on "${sep}"`);
```

### Total a column of numbers

*Workspace script.* Adds up one field of comma-separated lines and prints the
count, total and average. Lines where that field isn't a number are skipped.

```js
const column = 2;          // 1-based field number
const separator = ",";

let total = 0, count = 0;
for (const line of editor.lines()) {
  const n = parseFloat((line.split(separator)[column - 1] || "").trim());
  if (!isNaN(n)) { total += n; count++; }
}
print(`Rows: ${count}  Total: ${total}  Average: ${count ? (total / count).toFixed(2) : "-"}`);
```

### Sort the file with built-in commands

*Workspace script.* The same job as **Block → Sort**, done by running editor
commands from a script: mark the whole file, sort it, and remove the mark.

```js
editor.exec("MarkAll");       // the whole file as a line block
editor.exec("SortBlock");     // case-insensitive; "SortBlockDesc" for Z to A
editor.exec("UnmarkBlock");
editor.goto(1);
print("Sorted", editor.lineCount(), "lines");
```

### Add a header with the file name, date and version

*Workspace script.* Inserts a comment line at the top of the document, using
`editor.filename()` and `editor.version()`.

```js
const name = editor.filename().split(/[\\/]/).pop() || "untitled";
const today = new Date().toISOString().slice(0, 10);
const v = editor.version();

editor.insertLine(1, `# ${name} — edited ${today} with KooperEdit ${v.version}`);
editor.insertLine(2, "");
print("Header added to", name);
```

### Toggle a to-do checkbox

*Start-up snippet.* `Alt-9` turns the cursor line into a Markdown task
(`- [ ] …`), ticks it (`- [x] …`), and unticks it again.

```js
editor.addCommand("ToggleTodo", "Add, tick or untick a [ ] checkbox", () => {
  const n = editor.cursor().line;
  const line = editor.line();
  let next;
  if (line.includes("[ ]")) next = line.replace("[ ]", "[x]");
  else if (/\[x\]/i.test(line)) next = line.replace(/\[x\]/i, "[ ]");
  else next = line.replace(/^(\s*)(?:[-*] )?/, "$1- [ ] ");
  editor.setLine(n, next);
});
editor.addMenuItem("Text", "To-do chec&kbox", "ToggleTodo");
editor.bindKey("Alt-9", "ToggleTodo");
```

### Jump to the next line that matches

*Start-up snippet.* `Ctrl-K G` asks for a regular expression and moves to the
next line that matches it, wrapping round to the top of the file.

```js
editor.addCommand("NextMatch", "Go to the next line matching a regex", () => {
  const pattern = editor.prompt("Next line matching (regex):", "the end");
  if (pattern === null || pattern === "") return;
  const re = new RegExp(pattern, "i");
  const lines = editor.lines();
  const here = editor.cursor().line;       // 1-based, so lines[here] is the next line
  for (let k = 0; k < lines.length; k++) {
    const i = (here + k) % lines.length;
    if (re.test(lines[i])) {
      editor.goto(i + 1);
      editor.message(`Line ${i + 1}${i + 1 <= here ? " (wrapped)" : ""}`);
      return;
    }
  }
  editor.message(`No line matches /${pattern}/`);
});
editor.bindKey("Ctrl-K G", "NextMatch");
```

### Show the version on the status line

*Start-up snippet.* Adds an item to the **Help** menu that shows the version,
release and platform, using `editor.version()`.

```js
editor.addCommand("ShowVersion", "Show the KooperEdit version on the status line", () => {
  const v = editor.version();
  editor.message(`KooperEdit ${v.version} "${v.name}" (${v.date}) on ${v.platform}`);
});
editor.addMenuItem("Help", "&Version on the status line", "ShowVersion");
```

## More

- **Script → Examples** in the editor has more complete transforms: CSV ↔
  JSON, CSV → Markdown table, pretty-print JSON, INI → JSON, lines → SQL and
  others.
- [docs/script-workspace.md](docs/script-workspace.md) is a step-by-step guide
  to transforming files.
- [docs/configuration.md](docs/configuration.md) covers `init.js`, settings
  and colours.
- [docs/commands.md](docs/commands.md) lists every command with its keys.
