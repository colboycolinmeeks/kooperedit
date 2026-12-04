# The script workspace

The script workspace is for writing small JavaScript programs that **work on
the document you're editing**. Typical jobs are cleaning up messy text,
applying a batch of regex fixes, converting one file format to another, or
pulling information out of a file.

```
┌───────────────────────────────┬────────────────────────────────┐
│ L 1 C 1   [DOCUMENT] data.csv │ L 9 C 1  [SCRIPT · F5 run] x.js│
│  1 name,age,city              │  1 const rows = editor.lines();│
│  2 Ann,31,Leeds               │  2 ...                         │
│  3 Bob,4,York                 ├────────────────────────────────┤
│                               │ [Output]                       │
│                               │ ── x.js ▶ data.csv  14:02:11 ──│
│                               │ Converted 2 rows               │
│                               │ ✓ Done in 3ms — ...            │
└───────────────────────────────┴────────────────────────────────┘
```

- [Opening and closing](#opening-and-closing)
- [Running a script](#running-a-script)
- [Writing scripts](#writing-scripts)
- [Worked examples](#worked-examples)
- [Saving and reusing scripts](#saving-and-reusing-scripts)
- [Errors, undo and safety](#errors-undo-and-safety)
- [Tips](#tips)

## Opening and closing

Open the workspace with either of these:

- **Script → Workspace**;
- `Alt-Y`, in either key layout.

The file you were editing becomes the **document**, in the left pane. The
right side holds the **script**, a normal editable JavaScript file, above the
**output** pane, which is read-only.

The first time, the script pane opens `~/.config/kooperedit/transforms/scratch.js`,
which contains a short template. After that the workspace remembers the last
script you used.

Close the workspace the same way, or with **Window → Close window**. Your
original window layout comes back, showing the document as it is now.

| Key | In the workspace |
|---|---|
| `F5` | Run the script against the document (also **Script → Run script**). On a Chromebook, hold **Search** and press the fifth top-row key |
| `F6` / `Shift-F6` | Next / previous pane (or click a pane) |
| `Ctrl-O Z` / `Ctrl-K Z` | Zoom the current pane to full screen and back (QEdit / VS Code keys) |
| everything else | Works as normal in the current pane |

## Running a script

Press **F5**. While the script runs, the **document is the current buffer**,
so every function in the [editor API](scripting.md) works on the document:
`editor.text()`, `editor.lines()`, `editor.setLines()`, `editor.block()`,
`editor.exec("WrapPara")`, and so on.

The output pane is cleared and then shows, in order:

1. a header with the script name, the document name and the time;
2. everything the script printed with `print()` or `console.log()`;
3. a value line (`⇒ value`), if the script's last statement produced a value;
4. `✓ Done in 12ms — document changed …`, or `✗` and the error.

Focus returns to the script pane, so you can adjust the script and press F5
again.

## Writing scripts

Scripts are JavaScript, run by [goja](https://github.com/dop251/goja). Modern
syntax works: `let`/`const`, arrow functions, template strings, classes,
destructuring, `for…of`, `Map`/`Set`, spread, regex named groups,
`String.prototype.matchAll`, `padStart`, and so on. Some things are **not**
available:

- modules (`import`/`require`);
- timers (`setTimeout`);
- network access.

To read other files, use `editor.readFile()`; to run a command, use
`editor.shell()`.

The functions you'll use most:

```js
editor.text()                 // the whole document as one string
editor.setText(s)             // replace the whole document
editor.lines()                // array of lines
editor.setLines(array)        // replace the document with these lines
editor.block()                // the marked block/selection, or null
editor.replaceBlock(fn)       // fn(text) -> new text, for the block only
editor.newDocument(text, "name.ext")   // put the result in a NEW document
print(...)                    // write to the output pane (objects as JSON)
editor.prompt("Question:", "default")  // ask the user (null if cancelled)
```

**Changing the document in place vs. making a new one.** `setText` and
`setLines` replace the document's contents, and one undo restores the
original. `newDocument` keeps the original untouched and opens the result as
a new, unsaved document in the left pane. The original stays loaded: switch
back with `Alt-N`/`Alt-P` or `Ctrl-PgDn`/`Ctrl-PgUp`. Use `newDocument` for
format conversions (CSV → JSON and so on), and give it a file name so `Ctrl-S`
/ `Ctrl-K S` saves it in the right place. A name without a path goes next to
the original file.

**Working on part of the document.** Mark a block before running (Shift+arrows,
`Alt-L`, …). The script can then use it:

```js
const b = editor.block();
if (!b) throw new Error("mark the lines to convert first");
editor.replaceBlock(t => t.toUpperCase());
```

## Worked examples

**Script → Examples** loads any of these into the script pane, ready to run.
Undo in the script pane gets your own script back.

### 1. Tidy up whitespace

```js
const out = [];
for (const raw of editor.lines()) {
  const line = raw.replace(/\t/g, "    ").replace(/\s+$/, "");
  if (line === "" && out[out.length - 1] === "") continue;   // squeeze blank lines
  out.push(line);
}
editor.setLines(out);
print(`now ${out.length} lines`);
```

### 2. Several search-and-replace rules in one go

```js
const rules = [
  [/\r/g, ""],
  [/“|”/g, '"'], [/‘|’/g, "'"],
  [/(\d{2})\/(\d{2})\/(\d{4})/g, "$3-$2-$1"],   // dd/mm/yyyy -> ISO
];
let text = editor.text();
for (const [re, rep] of rules) {
  print(re, "→", (text.match(re) || []).length, "changes");
  text = text.replace(re, rep);
}
editor.setText(text);
```

### 3. CSV → JSON in a new document

```js
const [header, ...rows] = editor.lines().filter(l => l.trim()).map(l => l.split(","));
const data = rows.map(r => Object.fromEntries(header.map((h, i) => [h.trim(), r[i]?.trim() ?? ""])));
editor.newDocument(JSON.stringify(data, null, 2), "data.json");
print(data.length, "records");
```

(The built-in example has a full CSV parser that handles quoted fields with
commas and doubled quotes.)

### 4. Fixed-width report → CSV

```js
// Columns: name (0-19), qty (20-27), price (28-)
const out = ["name,qty,price"];
for (const l of editor.lines()) {
  if (!l.trim() || l.startsWith("---")) continue;
  const name = l.slice(0, 20).trim(), qty = l.slice(20, 28).trim(), price = l.slice(28).trim();
  out.push([name, qty, price].map(v => /[",]/.test(v) ? `"${v.replace(/"/g, '""')}"` : v).join(","));
}
editor.newDocument(out.join("\n"), "report.csv");
```

### 5. Pull information out without changing anything

```js
const counts = {};
for (const l of editor.lines()) {
  const m = l.match(/\b(ERROR|WARN|INFO)\b/);
  if (m) counts[m[1]] = (counts[m[1]] || 0) + 1;
}
print(counts);   // {"ERROR":3,"INFO":120,"WARN":7}
```

### 6. Ask for parameters

```js
const prefix = editor.prompt("Prefix each line with:", "- ");
if (prefix === null) throw new Error("cancelled");
editor.setLines(editor.lines().map(l => prefix + l));
```

### 7. Use an external tool

```js
// Format the JSON document with jq, if installed
editor.setText(editor.shell("jq .", editor.text()).trimEnd());
```

## Saving and reusing scripts

- **Save:** the script pane is an ordinary file, so save it with your usual
  key or **Script → Save script**.
- **New script:** **Script → New script** creates a file from the template.
  It is suggested in `~/.config/kooperedit/transforms/`, but you can put it
  anywhere.
- **Open:** **Script → Open script** loads another script into the pane.
  Enter on the empty prompt opens the file explorer.
- **Use a script as a command:** to turn a finished script into a command you
  can bind to a key or put on a menu, wrap it in `editor.addCommand` in
  `init.js`:

  ```js
  // ~/.config/kooperedit/init.js
  editor.addCommand("TidyWhitespace", "Tidy whitespace", function () {
    editor.setLines(editor.lines().map(l => l.replace(/\s+$/, "")));
  });
  editor.addMenuItem("Script", "Tidy whitespace", "TidyWhitespace");
  editor.bindKey("Ctrl-K 9", "TidyWhitespace");
  ```

  See [scripting.md](scripting.md) for more.

## Errors, undo and safety

- **Undo:** every run is one undo step in the document. Undo in the document
  (`Alt-Backspace` / `Ctrl-Z`) reverts the whole run. If a script fails
  partway through, the changes it made before the error are also one undo
  step, and the output says so.
- **Errors:** errors are shown in the output with their position, for example
  `ReferenceError: foo is not defined at scratch.js:3:1`, and the script
  pane's cursor jumps to that line.
- **Stopping on purpose:** `throw new Error("why")` ends a script early.
- **Runaway scripts:** a script that runs for more than **30 seconds** (for
  example, an endless loop) is stopped. Time spent waiting at a prompt doesn't
  count. Change the limit with `editor.option("scriptTimeout", 120)`, or with
  `"scriptTimeout"` in `settings.json`; `0` means no limit.
- **Saving is up to you:** scripts change the document in the editor only.
  Nothing is written to disk until you save, unless the script calls
  `editor.save()` or `editor.writeFile()`.

## Tips

- `print(obj)` prints objects and arrays as JSON, which makes it a quick way
  to inspect data.
- Ending a script with an expression shows its value. For example, a final
  line of `editor.lines().length` prints `⇒ 42`.
- Your `init.js` functions are available to workspace scripts, because they
  share the same JavaScript runtime. Put helpers you use often, such as a CSV
  parser, in `init.js`.
- Each run has its own scope for `const`/`let`, so running a script again
  never complains that something is "already declared". To keep a value
  between runs, store it on `globalThis`.
- Dealing with big files: `editor.lines()` and `editor.setLines()` handle
  hundreds of thousands of lines without trouble. Work on arrays and strings,
  and call `setText`/`setLines` once at the end rather than editing line by
  line.
