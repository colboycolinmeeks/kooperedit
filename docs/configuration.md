# Configuration

- [Command-line options](#command-line-options)
- [The configuration folder](#the-configuration-folder)
- [Start-up order](#start-up-order)
- [settings.json](#settingsjson)
- [init.js](#initjs)
- [Colours](#colours)
- [Environment variables](#environment-variables)

## Command-line options

```
ke [options] [+line] [file ...]
```

| Option | Meaning |
|---|---|
| `+N`, `-nN` | Start at line N of the first file |
| `-k LAYOUT`, `--keys LAYOUT`, `--keys=LAYOUT` | Key layout: `qedit` or `vscode`. Saved as the new default |
| `-s FILE` | Run a JavaScript file after the files are loaded (repeatable) |
| `--` | Treat everything after this as file names |
| `--version` | Print the version, release name and date, git commit, build date, Go version, platform and configuration folder |
| `-h`, `--help` | Print help |
| `--command-reference` | Print the Markdown command reference (used by `make docs`) |

File arguments may be wildcards or folders, which open the file explorer.

## The configuration folder

The folder is the first of these that applies:

1. `$KOOPEREDIT_HOME`
2. `$XDG_CONFIG_HOME/kooperedit`
3. `~/.config/kooperedit`

| Path | Purpose |
|---|---|
| `settings.json` | Options, written by the editor (see below) |
| `init.js` | Your start-up script. **Script → Edit init.js** creates a commented example |
| `scripts/*.js` | More start-up scripts, run in name order after `init.js` |
| `macros.json` | Keyboard macros saved with **Macro → Save macros** (not loaded automatically: use **Load macros**, or call `editor.exec("LoadMacros")`) |
| `transforms/` | The default folder for [script workspace](script-workspace.md) scripts. `scratch.js` is the default script |

## Start-up order

1. Built-in defaults.
2. `settings.json`.
3. The `--keys` option.
4. `init.js`, then `scripts/*.js`.
5. Files named on the command line, or the `File(s) to edit:` prompt.
6. `-s` scripts.

Because scripts run after `settings.json`, anything `init.js` sets wins. Note
that the options in force when you exit (including ones set by `init.js`) are
written back to `settings.json`.

## settings.json

The editor writes this file when you exit and when you close the Settings
dialog. You can also edit it by hand while the editor isn't running. Missing
entries keep their defaults.

```json
{
  "keymap": "qedit",
  "insert": true,
  "autoIndent": true,
  "wordWrap": false,
  "rightMargin": 72,
  "leftMargin": 0,
  "tabWidth": 8,
  "expandTabs": true,
  "showEOF": true,
  "backups": false,
  "printCommand": "lpr",
  "escMenu": true,
  "lineNumbers": true,
  "mouse": true,
  "scriptTimeout": 30
}
```

| Key | Meaning |
|---|---|
| `keymap` | `"qedit"` or `"vscode"` |
| `insert` | Start in insert mode (`false` = overwrite) |
| `autoIndent` | New lines copy the indentation of the line above |
| `wordWrap` | Wrap words at `rightMargin` while typing |
| `rightMargin`, `leftMargin` | Margins for word wrap, paragraph wrap and centring |
| `tabWidth` | Tab stop spacing (1–32) |
| `expandTabs` | `Tab` inserts spaces rather than a tab character |
| `showEOF` | Show the `<*** End of File ***>` line |
| `backups` | Keep the previous version as `file.bak` when saving |
| `printCommand` | Shell command that receives printed text on stdin |
| `escMenu` | `Esc` opens the menus in the QEdit layout |
| `lineNumbers` | Show line numbers |
| `mouse` | Mouse support (click, drag, wheel, right-click menu) |
| `scriptTimeout` | Seconds before a running script is stopped (`0` = never) |

## init.js

`init.js` is plain JavaScript run at start-up. See
[scripting.md](scripting.md) for the full API. A typical file:

```js
// Options (these override settings.json)
editor.option("tabWidth", 4);
editor.option("rightMargin", 100);

// Keys
editor.bindKey("Alt-T", () => editor.insert(new Date().toISOString().slice(0, 10)));
editor.bindKey("Ctrl-K Z", "ZoomWindow");

// A command on the menu
editor.addCommand("TrimTrailing", "Trim trailing whitespace", () =>
  editor.setLines(editor.lines().map(l => l.trimEnd())));
editor.addMenuItem("Text", "&Trim trailing whitespace", "TrimTrailing");

// Per-file settings
editor.on("open", name => editor.option("expandTabs", !/Makefile$/.test(name)));

// Colours
editor.setColor("linenumber", "yellow", "blue");
```

Errors in start-up scripts appear on the status line when the editor opens.
Fix them and use **Script → Reload startup scripts**.

## Colours

The default theme is QEdit's: white text on primary blue, with highlights in
white on green. Change any element with `editor.setColor(element, fg, bg[, bold])`
in `init.js`:

| Element | Used for | Default |
|---|---|---|
| `text` | Normal text | white on blue |
| `block` | Marked block or selection, search match | bold white on green |
| `eof` | The End of File marker | white on blue |
| `linenumber` | Line numbers | light cyan on blue |
| `status` | Active window's status line | black on cyan |
| `statusdim` | Other windows' status lines | silver on grey |
| `message` | Messages | bold white on blue |
| `error` | Error messages | bold white on maroon |
| `menubar`, `menuhot` | Menu bar, and its hotkey letters | black / maroon on cyan |
| `menu`, `menuitemhot` | Menu items, and their hotkey letters | white / yellow on blue |
| `menusel`, `menuselhot` | The highlighted menu item | white / yellow on green |
| `menudisabled` | Unavailable menu items | grey on blue |
| `box`, `boxtitle` | Dialog boxes and their titles | white / yellow on blue |
| `input` | Text input fields | bold white on green |
| `help`, `helpkey` | Help text, and highlighted keys | white / yellow on blue |

Colours can be given in three forms:

- **Names:** `black`, `white`, `blue`, `navy`, `lightblue`, `green`, `lime`,
  `cyan`, `teal`, `lightcyan`, `red`, `maroon`, `yellow`, `olive`, `orange`,
  `magenta`, `purple`, `gray`/`grey`, `darkgray`, `silver`/`lightgray`.
  These map to fixed entries in the 256-colour palette, so your terminal's
  colour scheme doesn't change them.
- **Palette numbers:** `0`–`255`, or `color231`.
- **RGB:** `#rrggbb`. It is used exactly on terminals that support true
  colour; elsewhere the nearest palette colour is used.

```js
// A dark theme
editor.setColor("text", "silver", "#1e1e1e");
editor.setColor("eof", "darkgray", "#1e1e1e");
editor.setColor("linenumber", "darkgray", "#1e1e1e");
editor.setColor("block", "white", "#264f78");
```

The cursor is always drawn white. It is set as an exact colour, which most
terminals honour.

## Environment variables

| Variable | Effect |
|---|---|
| `KOOPEREDIT_HOME` | Use this folder for configuration |
| `XDG_CONFIG_HOME` | Standard config base folder |
| `SHELL` | Shell used by `F9` / shell commands (default `/bin/sh`) |
| `TERM` | Terminal type. `xterm-256color` or similar is recommended |
| `COLORTERM=truecolor` | Tells the editor the terminal supports exact RGB colours |
| `NO_COLOR` | Disables colour |
