# KooperEdit user guide

KooperEdit (`ke`) is a full-screen terminal text editor modelled on QEdit, the
DOS editor from SemWare. This guide covers everyday use. For keys, see the
[command reference](commands.md). For automation, see
[scripting](scripting.md) and the [script workspace](script-workspace.md).

- [Starting the editor](#starting-the-editor)
- [The screen](#the-screen)
- [Keyboard layouts](#keyboard-layouts)
- [Menus](#menus)
- [Editing text](#editing-text)
- [Blocks and selections](#blocks-and-selections)
- [Copy, cut and paste](#copy-cut-and-paste)
- [Undo](#undo)
- [Searching and replacing](#searching-and-replacing)
- [Files and the file explorer](#files-and-the-file-explorer)
- [Windows](#windows)
- [Keyboard macros](#keyboard-macros)
- [The mouse](#the-mouse)
- [Settings](#settings)
- [Other features](#other-features)
- [Terminal tips](#terminal-tips)

---

## Starting the editor

```
ke [options] [+line] [file ...]
```

| Example | What it does |
|---|---|
| `ke notes.txt` | Edit `notes.txt` (a new file if it doesn't exist) |
| `ke *.go` | The shell expands this: every Go file is loaded |
| `ke '*.go'` | Quoted: opens the file explorer showing `*.go` files |
| `ke src/` | Opens the file explorer in `src/` |
| `ke +120 main.go` | Starts at line 120 (`-n120` also works) |
| `ke --keys vscode file` | Uses the VS Code key layout, and remembers it |
| `ke -s fix.js file` | Runs a JavaScript file after loading |
| `ke` | Shows the opening screen, with the version, and asks `File(s) to edit:`. Type names, press **Enter** on the empty line for the explorer, or **Esc** to quit |
| `ke --version` | Prints the version, release name, git commit, build date and platform, then exits |

Several files can be loaded at once. Move between them with `Alt-N`/`Alt-P`
(QEdit layout) or `Ctrl-PgDn`/`Ctrl-PgUp` (VS Code layout), or pick one from
**File → List loaded files**.

## The screen

```
 L 12     C 5    Insert Indent Wrap                  *  src/main.go
  1 package main
  2
  3 import "fmt"
 ...
    <*** End of File ***>
```

- **Status line** (top of each window):
  - the line (`L`) and column (`C`);
  - mode flags: `Insert` (otherwise overwrite), `Indent` (auto-indent),
    `Wrap` (word wrap) and `RecMacro` while a macro is being recorded;
  - `*` if the file has unsaved changes;
  - the file name.

  Messages and errors briefly replace the status line, and disappear at the
  next key press.
- **Line numbers** are shown on the left. Turn them on and off with `F12`,
  `Ctrl-K N` (QEdit layout), **Misc → Line numbers**, or Settings.
- **`<*** End of File ***>`** marks the end of the text, as in QEdit.
- **Colours** are QEdit's: white text on blue, with marked blocks, the
  selected menu item and input fields in white on green.
- **The cursor** is white. It is an underline in insert mode and a block in
  overwrite mode.

## Keyboard layouts

There are two complete layouts:

- **QEdit** (default): QEdit's Alt keys, plus WordStar `Ctrl` keys and the
  `Ctrl-K`, `Ctrl-Q` and `Ctrl-O` two-key commands. Press `Ctrl-K` and then
  a letter. The status line shows `^K` while it waits for the second key, and
  the letter can be typed with or without Ctrl.
- **VS Code**: `Ctrl-C/X/V/Z/Y`, `Ctrl-S`, `Ctrl-F`, Shift selection,
  `Alt-Up/Down` to move lines, `Ctrl-/` to comment, `F1` command palette, and
  so on.

Switch layouts with **Misc → VS Code keys**, **Settings** (`Alt-V` in the
QEdit layout, `Ctrl-K ,` in the VS Code layout), or `ke --keys vscode|qedit`.
The choice is saved.

Some keys work in both layouts:

- Shift+arrow selection;
- `Alt-Up/Down` (move lines) and `Alt-Shift-Up/Down` (copy lines);
- `Ctrl-/` (toggle comment);
- `Alt-Y` (script workspace);
- `F12` (line numbers).

The full list of commands and keys is in [commands.md](commands.md). The
editor itself can show it too: **F1** shows help in the QEdit layout
(`Ctrl-K H` in the VS Code layout), and **Help → List commands** (or `F1` in
the VS Code layout) lists every command. You can run a command from that
list. The top line of the help screen shows the version.

## Menus

| Menu | Contents |
|---|---|
| **File** | Edit (open) a file, new, next/previous/list files, save, save as, save all, rename, insert a file, quit file |
| **Block** | Mark char/line/column/word, begin/end, unmark, copy, move, delete, fill, sort, shift, scrap cut/copy/paste, write a block to a file, read a file as a block |
| **Text** | Undo, redo, undelete, restore line, add/split/join/duplicate/delete lines, wrap a paragraph, centre, change case, ASCII chart, date and time |
| **Search** | Find, replace, again, incremental search, go to line or column, match brackets, previous position, block start/end |
| **Window** | Split, next, previous, zoom, grow, shrink, close, one window |
| **Macro** | Record/stop, play, repeat, list, save and load macros, run a command by name |
| **Script** | Script workspace, run, clear output, new/open/save script, examples, run a JavaScript file, evaluate JavaScript, edit `init.js`, reload startup scripts |
| **Print** | Print the file or block, set the print command, form feed |
| **Misc** | Insert, indent, wrap, tabs, line numbers, VS Code keys and mouse toggles (ticked when on), margins, tab width, settings, shell, OS command, entry screen, list commands |
| **Quit** | Exit, save all and exit, quit file, save and quit file |
| **Help** | Help, list commands, **What's new** (the release notes for this version), **About** (version and build details) |

How to use the menus:

- **Opening:** `Esc` (QEdit layout), `F10`, or `Alt`+letter in the VS Code
  layout, which opens that menu.
- **Keyboard:** the arrow keys move around, **Enter** chooses, the
  highlighted letter chooses directly, and **Esc** closes.
- **Mouse:** click a menu title or an item.
- **Keys:** each item shows its key in the current layout.

## Editing text

| | |
|---|---|
| **Insert / overwrite** | `Ins` (also `Ctrl-V` in the QEdit layout) |
| **Auto-indent** | `Enter` lines the new line up with the one above. Toggle with `Ctrl-Q N` or **Misc → Auto indent** |
| **Word wrap** | Typing past the right margin wraps the word onto a new line. Toggle with `Ctrl-Q W`. Set the margin with `Ctrl-O R` |
| **Wrap paragraph** | `Alt-B` / `Ctrl-B` reflows the paragraph to the margins |
| **Tabs** | With **Expand tabs** on (the default), `Tab` inserts spaces up to the next tab stop. Files that contain tabs are displayed with them expanded |
| **Free cursor** | In the QEdit layout the cursor can go past the end of a line, as in QEdit; typing there pads with spaces. The VS Code layout keeps the cursor within the text |
| **Lines** | `F2` add a line below, `Ctrl-N`/`Alt-S` split, `Alt-J` join, `F4` duplicate, `Ctrl-Y` delete (QEdit layout) |
| **Words** | `Ctrl-T` deletes the word to the right, `Ctrl-Del` too (VS Code layout) |
| **Literal** | `Ctrl-P` then any key inserts that control character |
| **Comments** | `Ctrl-/` comments or uncomments the line or selected lines. The prefix (`//`, `#`, `--`, `;`, …) is chosen from the file type |
| **Move lines** | `Alt-Up` / `Alt-Down` move the line or selected lines. Add Shift to copy them instead |
| **Indent** | `Tab` / `Shift-Tab` on a multi-line selection (VS Code layout), `F7`/`F8` shift by one column, `Shift-F7`/`Shift-F8` by a tab stop |
| **Case** | `Ctrl-K U` / `Ctrl-K L` / `Ctrl-K F` upper/lower/flip the block, or the word at the cursor |
| **ASCII chart** | `Alt-1` (QEdit layout) or **Text → ASCII chart**: pick a character to insert |

## Blocks and selections

KooperEdit has QEdit's three kinds of block, and only one block exists at a time:

| Type | Mark with (QEdit layout) | Covers |
|---|---|---|
| **Character** | `Alt-A` at the start, move, `Alt-A` at the end. Or `Ctrl-K B` … `Ctrl-K K` | Text from one character to another, inclusive |
| **Line** | `Alt-L` … `Alt-L` | Whole lines |
| **Column** | `Alt-K` … `Alt-K` | A rectangle of columns, which is useful for tables |

While a block is being marked it follows the cursor. Pressing a different mark
key changes the block's type. `Alt-U` unmarks it.

**Selections** are made with Shift+arrows, Shift+Home/End,
Ctrl+Shift+arrows, or by dragging the mouse. They are character blocks. What
happens next depends on the layout:

- **VS Code layout:** a selection behaves as in VS Code. Typing,
  `Backspace`, `Del`, `Enter` or paste replaces it, and moving the cursor
  without Shift removes it.
- **QEdit layout:** blocks *persist*, as in QEdit. They stay marked while you
  move around, and work with the block commands.

Block commands (QEdit keys, with the menu equivalents in **Block**):

| | |
|---|---|
| `Alt-C` | Copy the block to the cursor. Line blocks go below the cursor line, column blocks at the cursor column |
| `Alt-M` | Move the block to the cursor. This also works between files |
| `Alt-G` | Delete the block (it can be brought back with `Ctrl-U`, *unkill*) |
| `Alt-F` | Fill the block with a character |
| `Alt-W` | Write the block to a file (asks whether to overwrite or append) |
| `Alt-R` | Read a file into the text as a line block (Enter on the empty prompt browses) |
| **Block → Sort** | Sort the lines. With a column block, sort by the text in those columns |
| `F7` / `F8` | Shift the block's lines left or right |
| `Ctrl-Q B` / `Ctrl-Q K` | Go to the beginning or end of the block |

## Copy, cut and paste

The **scrap buffer** is the editor's clipboard.

| | QEdit layout | VS Code layout |
|---|---|---|
| Copy | `Ctrl-Ins` | `Ctrl-C`, `Ctrl-Ins` |
| Cut | `Shift-Del` | `Ctrl-X`, `Shift-Del` |
| Paste | `Shift-Ins` | `Ctrl-V`, `Shift-Ins` |

- **Nothing selected:** copy and cut act on the **current line**, which is how
  both QEdit and VS Code behave.
- **Pasting whole lines:** lines go below the cursor line in the QEdit layout,
  and above it in the VS Code layout, matching each editor.
- **Column blocks** paste as columns.
- **System clipboard:** copy and cut also send the text to your system
  clipboard through the terminal (OSC 52), if the terminal allows it.
- **Your terminal's paste key** (for example `Ctrl-Shift-V`) inserts the
  text exactly as it is, without auto-indent or word wrap.
- **Middle-click** pastes the scrap buffer at the click.

## Undo

- **Undo** (`Alt-Backspace` / `Ctrl-Q U`, or `Ctrl-Z` in the VS Code layout)
  and **Redo** (`Ctrl-Q O`, or `Ctrl-Y`). Consecutive typing is undone as one
  step.
- **Unkill** (`Ctrl-U`, QEdit layout) brings back the last deleted line,
  word or block at the cursor, as in QEdit. It keeps the last 50 deletions.
- **Restore line** (`Ctrl-Q L`) puts the cursor line back the way it was
  when the cursor arrived on it.
- A JavaScript function or script workspace run is undone as a single step.

## Searching and replacing

**Find** (`Ctrl-Q F`) asks for the text and then for options:

| Option | Meaning |
|---|---|
| `B` | Search **b**ackwards |
| `G` | **G**lobal: start at the beginning (or end, with `B`) of the file |
| `L` | **L**ocal: search only inside the marked block |
| `I` | **I**gnore case |
| `W` | **W**hole words only |
| `X` | Regular e**x**pression ([Go syntax](https://pkg.go.dev/regexp/syntax)). In a replacement, `$1`, `$2`, … insert the groups |
| `N` | **N**o prompting when replacing (replace all) |

**Replace** (`Ctrl-Q A`) asks `Replace (Yes/No/Only/Rest/Quit)` at each match:

- **Only** replaces this match and stops;
- **Rest** replaces all the remaining matches without asking.

The status line reports how many changes were made.

Other search commands:

- **Again:** `Ctrl-L` or `F3` repeats the last find or replace, and
  `Shift-F3` finds backwards (VS Code layout).
- **Quick find / replace** (VS Code layout): `Ctrl-F` and `Ctrl-R` search
  case-insensitively without the options prompt. If a short selection exists,
  it becomes the search text.
- **Incremental search** (`Alt-F3`): the cursor jumps as you type. `Ctrl-L`
  goes to the next match, **Enter** stops there, and **Esc** goes back.
- **Go to line** is `Ctrl-J` (QEdit) or `Ctrl-G` (VS Code), and go to column
  is `Ctrl-Q J`.
- **Match bracket** (`Ctrl-Q [`) jumps between `()`, `[]`, `{}` and `<>`.
- **Previous position** (`Ctrl-Q P`) returns to where you were before a
  jump.

## Files and the file explorer

**Open a file** with `Alt-E` (QEdit) or `Ctrl-O` (VS Code) and type one or
more names. To browse instead:

- **Enter on the empty prompt** opens the **file explorer**;
- a **directory name**, or a **wildcard** such as `src/*.go`, opens the
  explorer there, showing only matching files;
- `Ctrl-P` (VS Code layout) opens the explorer directly.

```
╔═ Select File ═════════════════════════════════════════════════╗
║ /home/me/project                                              ║
║ ../                                                           ║
║ docs/                                  <DIR>  2026-11-14 19:31║
║ main.go                                  3.5K  2026-11-15 09:02║
║  Enter open · Backspace up · ~ home · . hidden · type to jump ║
╚═══════════════════════════════════════════════════════════════╝
```

| Key | Action |
|---|---|
| `Enter` / `Right` | Open the file, or go into the folder |
| `Backspace` / `Left` | Go up to the parent folder |
| `~` / `/` | Go to your home folder / the root |
| `.` | Show or hide hidden files |
| letters | Jump to the first name starting with what you've typed |
| `Esc` | Cancel |

Saving and closing:

- **Save:** `Ctrl-K S` (QEdit) or `Ctrl-S` (VS Code). **Save as:** `Ctrl-K A`
  or **File → Save as**.
- **Save all:** **File → Save all** (`Ctrl-K S` in the VS Code layout).
- **Saving is safe:** the file is written to a temporary file first and then
  renamed, so a failed save can't truncate it.
- **Backups:** **Settings → Make .bak backups** keeps the previous version as
  `name.bak`.
- **Rename:** `Alt-O` changes the current file's name; the file is saved
  under the new name next time.
- **Closing a file:** `Ctrl-K Q` (QEdit) or `Ctrl-W` (VS Code) asks whether
  to save first. `Ctrl-K X` / `Ctrl-K D` save and close.
- **Exiting:** `Alt-X` or `Ctrl-Q` asks about each modified file.
- **Line endings:** Windows (CRLF) line endings are detected and kept.

## Windows

| Key (QEdit) | Action |
|---|---|
| `Ctrl-O H` | Split the window horizontally (up to 8 windows) |
| `Ctrl-O N` / `Ctrl-O P` | Next / previous window (`F6` / `Shift-F6` in the VS Code layout) |
| `Ctrl-O Z` | Zoom: the window fills the screen; press again to restore |
| `Ctrl-O G` / `Ctrl-O S` | Grow / shrink the window |
| `Ctrl-O C` / `Ctrl-O O` | Close this window / close all the others |

Windows on the same file share the text, and edits show in both. Load a
different file into a window with `Alt-E`. Clicking a window makes it the
active one.

The [script workspace](script-workspace.md) is a special three-pane layout
with the document on the left and the script and output on the right.

## Keyboard macros

1. Press `Ctrl-K M` (**Macro → Record**). The editor asks for a key to assign
   the macro to. Press any key, such as `Alt-1` or `F11`, or **Enter** for
   the *scrap* macro.
2. Type, move and use commands as usual. `RecMacro` shows on the status line.
3. Press `Ctrl-K M` again to stop.

To use a macro:

- **Play:** press the key you assigned, or `Ctrl-K P` for the scrap macro.
- **Repeat:** **Macro → Repeat** plays the scrap macro N times.
- **Prompts:** macros replay keystrokes, so they can also answer prompts such
  as a search.
- **Save and load:** **Macro → Save macros** writes them to
  `~/.config/kooperedit/macros.json`, and **Load macros** reads them back.

For anything more complicated, use [JavaScript](scripting.md).

## The mouse

| Action | Effect |
|---|---|
| Click | Place the cursor and make that window active |
| Drag | Select. Dragging past the top or bottom scrolls |
| Double-click / triple-click | Select a word / a line |
| Shift-click | Extend the selection |
| Wheel | Scroll three lines |
| Middle-click | Paste the scrap buffer |
| **Right-click** | Context menu (below) |

The **right-click menu** offers:

- **Cut**, **Copy**, **Paste**, **Delete**: these act on the line ("Cut
  line", …) when nothing is selected;
- **Select word**, **Select line**, **Select all**;
- **Undo**, **Redo**;
- **Find "word"** for the word under the pointer, **Find…**, **Go to line…**;
- **Toggle comment**, **Indent**, **Outdent**;
- **Sort lines**, when lines are selected;
- **Open *file***, when the text under the pointer names a file that exists.
  It understands forms like `path/to/file.go:42` and paths relative to the
  current file.

Items that can't be used are greyed out. Right-clicking inside a selection
keeps it; right-clicking elsewhere moves the cursor there first.

While the mouse is on, most terminals still let you make *their* text
selection by holding **Shift** (Option/Alt on some Mac terminals). To give
the mouse back to the terminal completely, use **Misc → Mouse**.

## Settings

**Misc → Settings** (`Alt-V` in the QEdit layout, `Ctrl-K ,` in the VS Code
layout) lists the options. **Enter** changes the highlighted one, and **Esc**
closes the list and saves. Settings are also saved when you exit, to
`~/.config/kooperedit/settings.json`; see [configuration](configuration.md).

| Setting | Default |
|---|---|
| Keyboard layout | qedit |
| Mouse | On |
| Line numbers | On |
| Insert mode | On |
| Auto indent | On |
| Word wrap | Off |
| Right margin / left margin | 72 / 0 |
| Tab width | 8 |
| Expand tabs | On |
| Show EOF marker | On |
| Make .bak backups | Off |
| Escape opens menu | On |

## Other features

- **Placemarks:** `Ctrl-K 0`–`9` set one, and `Ctrl-Q 0`–`9` jump to it,
  across files.
- **Shell:** `F9` opens your shell; type `exit` to return. `Alt-F9` runs a
  single command and shows its output. `Ctrl-Space` (which is `` Ctrl-` `` in
  most terminals) opens the shell in the VS Code layout.
- **Show entry screen:** `Ctrl-O E` / `Alt-Z` shows the terminal as it was
  before the editor started.
- **Printing:** **Print → Print file / block** pipes the text into a command,
  `lpr` by default. Change it with **Print → Set print command**, for example
  `lp -d myprinter` or `cat > ~/out.txt`.
- **Date and time:** **Text → Insert date / time**.
- **Run a command by name:** `Alt-F10` (QEdit) or `F1` (VS Code), or
  **Macro → Run command**.

## Terminal tips

- **Keys a terminal can't send:**
  - `Ctrl-H` arrives as Backspace;
  - `Ctrl-I` arrives as Tab, `Ctrl-M` as Enter, and `Ctrl-[` as Esc;
  - `Ctrl-Shift`+letter arrives the same as `Ctrl`+letter;
  - `Ctrl-Tab` usually doesn't arrive at all.

  The layouts avoid these. For example, VS Code's Replace is on `Ctrl-R`.
- **Chromebooks:** ChromeOS takes `Ctrl-Tab` and `Ctrl-Shift-Tab` (including
  holding Ctrl while pressing Tab) to switch tabs or windows, so the editor
  never binds them. Function keys are the top-row keys with **Search** held:
  for example `Search`+the fifth top-row key is `F5`. Everything on a function
  key is also in the menus.
- **Alt keys:** on macOS, set your terminal to use Option as Meta/Alt
  (Terminal: *Use Option as Meta key*; iTerm2: *Left Option key: Esc+*).
- **The Esc key:** the editor waits briefly after `Esc` to tell it apart from
  an Alt key sequence, which is normal.
- **Ctrl-S and Ctrl-Q:** these aren't swallowed by flow control while the
  editor is running.
- **Colours:** the editor uses the fixed 256-colour palette. If your terminal
  only supports 8 or 16 colours, they will be approximated.
