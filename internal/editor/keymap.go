// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package editor

import (
	"fmt"
	"sort"
	"strings"
)

// Bind assigns a key spec (e.g. "Ctrl-K B", "alt+x", "F2") to a command.
func (e *Editor) Bind(spec string, b Binding) {
	k := NormalizeKeySpec(spec)
	e.keymap[k] = b
	if i := strings.Index(k, " "); i > 0 {
		e.prefixes[k[:i]] = true
	}
}

func (e *Editor) Unbind(spec string) { delete(e.keymap, NormalizeKeySpec(spec)) }

// defaultKeys installs the QEdit / WordStar compatible key assignments.
func (e *Editor) defaultKeys() {
	m := map[string]string{
		// cursor movement
		"Up": "CursorUp", "Down": "CursorDown", "Left": "CursorLeft", "Right": "CursorRight",
		"Ctrl-E": "CursorUp", "Ctrl-X": "CursorDown", "Ctrl-S": "CursorLeft", "Ctrl-D": "CursorRight",
		"Ctrl-Left": "WordLeft", "Ctrl-Right": "WordRight", "Ctrl-A": "WordLeft", "Ctrl-F": "WordRight",
		"Home": "BegLine", "End": "EndLine", "Ctrl-Q S": "BegLine", "Ctrl-Q D": "EndLine",
		"PgUp": "PageUp", "PgDn": "PageDown", "Ctrl-R": "PageUp", "Ctrl-C": "PageDown",
		"Ctrl-PgUp": "BegFile", "Ctrl-PgDn": "EndFile", "Ctrl-Q R": "BegFile", "Ctrl-Q C": "EndFile",
		"Ctrl-Home": "TopOfScreen", "Ctrl-End": "BottomOfScreen", "Ctrl-Q E": "TopOfScreen", "Ctrl-Q X": "BottomOfScreen",
		"Ctrl-W": "ScrollUp", "Ctrl-Z": "ScrollDown", "Ctrl-Up": "ScrollUp", "Ctrl-Down": "ScrollDown",
		"Alt-Left": "ScrollLeft", "Alt-Right": "ScrollRight",
		"Ctrl-J": "GotoLine", "Ctrl-Q I": "GotoLine", "Ctrl-Q J": "GotoColumn", "Ctrl-Q P": "PrevPosition",
		"Ctrl-Q [": "MatchPairs", "Ctrl-Q ]": "MatchPairs",
		"Shift-F5": "MakeCtrOfScreen", "F5": "MakeTopOfScreen", "Ctrl-Q T": "MakeTopOfScreen", "Ctrl-Q Z": "MakeCtrOfScreen",
		"Tab": "Tab", "Shift-Tab": "TabLeft",

		// editing
		"Enter": "CReturn", "Backspace": "Backspace", "Del": "DelChar", "Ctrl-G": "DelChar",
		"Ctrl-Y": "DelLine", "Alt-D": "DelLine", "Ctrl-Q Y": "DelToEol", "F6": "DelToEol", "Ctrl-Q Del": "DelBegLine",
		"Ctrl-T": "DelRtWord", "Ctrl-Backspace": "DelLtWord", "Alt-Backspace": "Undo",
		"F2": "AddLine", "Ctrl-N": "SplitLine", "Alt-S": "SplitLine", "Alt-J": "JoinLine", "F4": "DupLine",
		"Ctrl-U": "UnKill", "Ctrl-Q L": "RestoreLine", "Ctrl-Q U": "Undo", "Ctrl-Q O": "Redo",
		"Ins": "ToggleInsert", "Ctrl-V": "ToggleInsert", "Ctrl-Q W": "ToggleWordWrap", "Ctrl-K N": "ToggleLineNumbers", "F12": "ToggleLineNumbers", "Ctrl-Q N": "ToggleIndent",
		"Ctrl-P": "Literal", "Alt-B": "WrapPara", "Ctrl-B": "WrapPara", "Ctrl-O T": "CenterLine",
		"Ctrl-O R": "SetRightMargin", "Ctrl-O L": "SetLeftMargin", "Ctrl-O I": "SetTabWidth",
		"Alt-I":    "ToggleTabsExpand",
		"Ctrl-K U": "UpperCase", "Ctrl-K L": "LowerCase", "Ctrl-K F": "FlipCase",
		"Alt-1": "AsciiChart",

		// blocks
		"Alt-A": "MarkCharacter", "Alt-L": "MarkLine", "Alt-K": "MarkColumn", "Alt-U": "UnmarkBlock",
		"Ctrl-K B": "MarkBlockBegin", "Ctrl-K K": "MarkBlockEnd", "Ctrl-K H": "UnmarkBlock", "Ctrl-K T": "MarkWord",
		"Ctrl-Q B": "GotoBlockBeg", "Ctrl-Q K": "GotoBlockEnd",
		"Alt-C": "CopyBlock", "Alt-M": "MoveBlock", "Alt-G": "DeleteBlock", "Alt-F": "FillBlock",
		"Ctrl-K C": "CopyBlock", "Ctrl-K V": "MoveBlock", "Ctrl-K Y": "DeleteBlock",
		"Alt-W": "WriteBlock", "Alt-R": "ReadBlock", "Ctrl-K W": "WriteBlock", "Ctrl-K R": "ReadBlock",
		"F7": "ShiftLeft", "F8": "ShiftRight", "Shift-F7": "ShiftLeftTab", "Shift-F8": "ShiftRightTab",
		"Ctrl-K ,": "ShiftLeft", "Ctrl-K .": "ShiftRight",
		"Ctrl-Ins": "Copy", "Shift-Del": "Cut", "Shift-Ins": "Paste", "Ctrl-K Ins": "PasteOver",

		// search
		"Ctrl-Q F": "Find", "Ctrl-Q A": "FindReplace", "Ctrl-L": "RepeatFind", "F3": "RepeatFind",
		"Alt-F3": "IncrementalSearch",

		// files
		"Alt-E": "EditFile", "Alt-N": "NextFile", "Alt-P": "PrevFile", "Alt-0": "ListFiles",
		"Alt-O": "ChangeFilename", "Ctrl-K S": "SaveFile", "Ctrl-K D": "SaveAndQuitFile", "Ctrl-K X": "SaveAndQuitFile",
		"Ctrl-K Q": "QuitFile", "Alt-Q": "QuitFile", "Alt-X": "Exit", "F10": "SaveFile", "Ctrl-K A": "SaveAs",

		// windows
		"Ctrl-O H": "HorizontalWindow", "Ctrl-O N": "NextWindow", "Ctrl-O P": "PrevWindow",
		"Ctrl-O Z": "ZoomWindow", "Ctrl-O C": "CloseWindow", "Ctrl-O O": "OneWindow",
		"Ctrl-O G": "GrowWindow", "Ctrl-O S": "ShrinkWindow", "Alt-H": "Help",
		"F11": "NextWindow",

		// misc
		"F1": "Help", "Escape": "EscMenu", "F9": "Shell", "Alt-F9": "DosCommand", "Ctrl-O E": "ShowEntryScreen",
		"Alt-Z": "ShowEntryScreen", "Ctrl-K M": "MacroRecord", "Ctrl-K P": "MacroPlay", "Alt-F10": "ExecCommand",
		"Ctrl-K J": "EvalJS", "Alt-V": "Settings",
	}
	for i := 0; i <= 9; i++ {
		m[fmt.Sprintf("Ctrl-K %d", i)] = fmt.Sprintf("SetMark%d", i)
		m[fmt.Sprintf("Ctrl-Q %d", i)] = fmt.Sprintf("GotoMark%d", i)
	}
	for k, c := range m {
		e.Bind(k, Binding{Cmd: c})
	}
	// Ctrl-K, Ctrl-Q, Ctrl-O are always prefixes.
	e.prefixes["Ctrl-K"] = true
	e.prefixes["Ctrl-Q"] = true
	e.prefixes["Ctrl-O"] = true

}

func (e *Editor) buildMenus() {
	it := func(label, cmd string) *MenuItem { return &MenuItem{Label: label, Cmd: cmd} }
	sep := &MenuItem{Sep: true}
	chk := func(label, cmd string, f func() bool) *MenuItem {
		return &MenuItem{Label: label, Cmd: cmd, Check: f}
	}
	e.menus = []*Menu{
		{Title: "&File", Items: []*MenuItem{
			it("&Edit file...", "EditFile"),
			it("&New file", "NewFile"),
			it("Ne&xt file", "NextFile"),
			it("&Previous file", "PrevFile"),
			it("&List loaded files", "ListFiles"),
			sep,
			it("&Save", "SaveFile"),
			it("Save as...", "SaveAs"),
			it("Save &all", "SaveAllFiles"),
			it("&Change name...", "ChangeFilename"),
			it("&Insert file...", "ReadBlock"),
			sep,
			it("Save and &quit file", "SaveAndQuitFile"),
			it("Quit file", "QuitFile"),
		}},
		{Title: "&Block", Items: []*MenuItem{
			it("Mark &character", "MarkCharacter"),
			it("Mark &line", "MarkLine"),
			it("Mark colum&n", "MarkColumn"),
			it("Mark &word", "MarkWord"),
			it("&Begin block", "MarkBlockBegin"),
			it("&End block", "MarkBlockEnd"),
			it("&Unmark", "UnmarkBlock"),
			sep,
			it("C&opy block", "CopyBlock"),
			it("&Move block", "MoveBlock"),
			it("&Delete block", "DeleteBlock"),
			it("&Fill block...", "FillBlock"),
			it("Sor&t block", "SortBlock"),
			it("Shift left", "ShiftLeft"),
			it("Shift right", "ShiftRight"),
			sep,
			it("Cut to scrap", "Cut"),
			it("Copy to scrap", "Copy"),
			it("&Paste scrap", "Paste"),
			it("Paste o&verwrite", "PasteOver"),
			sep,
			it("Write block to file...", "WriteBlock"),
			it("&Read file as block...", "ReadBlock"),
		}},
		{Title: "&Text", Items: []*MenuItem{
			it("&Undo", "Undo"),
			it("&Redo", "Redo"),
			it("Un&delete (unkill)", "UnKill"),
			it("Restore &line", "RestoreLine"),
			sep,
			it("&Add line", "AddLine"),
			it("&Split line", "SplitLine"),
			it("&Join line", "JoinLine"),
			it("Duplicate line", "DupLine"),
			it("Delete line", "DelLine"),
			it("Delete to e&nd of line", "DelToEol"),
			sep,
			it("&Wrap paragraph", "WrapPara"),
			it("&Center line", "CenterLine"),
			it("Upper case", "UpperCase"),
			it("Lower case", "LowerCase"),
			it("&Flip case", "FlipCase"),
			sep,
			it("ASCII c&hart", "AsciiChart"),
			it("Insert dat&e", "InsertDate"),
			it("Insert &time", "InsertTime"),
		}},
		{Title: "&Search", Items: []*MenuItem{
			it("&Find...", "Find"),
			it("Find & &replace...", "FindReplace"),
			it("&Again", "RepeatFind"),
			it("&Incremental search", "IncrementalSearch"),
			sep,
			it("&Go to line...", "GotoLine"),
			it("Go to &column...", "GotoColumn"),
			it("&Match brackets", "MatchPairs"),
			it("&Previous position", "PrevPosition"),
			it("&Beginning of block", "GotoBlockBeg"),
			it("&End of block", "GotoBlockEnd"),
		}},
		{Title: "&Window", Items: []*MenuItem{
			it("&Split horizontally", "HorizontalWindow"),
			it("&Next window", "NextWindow"),
			it("&Previous window", "PrevWindow"),
			it("&Zoom", "ZoomWindow"),
			it("&Grow", "GrowWindow"),
			it("S&hrink", "ShrinkWindow"),
			it("&Close window", "CloseWindow"),
			it("&One window", "OneWindow"),
		}},
		{Title: "&Macro", Items: []*MenuItem{
			it("&Record / stop", "MacroRecord"),
			it("&Play scrap macro", "MacroPlay"),
			it("Repea&t scrap macro...", "MacroRepeat"),
			it("&List macros", "ListMacros"),
			it("&Save macros...", "SaveMacros"),
			it("L&oad macros...", "LoadMacros"),
			sep,
			it("Run &command...", "ExecCommand"),
		}},
		{Title: "Sc&ript", Items: []*MenuItem{
			chk("&Workspace (document | script | output)", "ScriptWorkspace", func() bool { return e.ws.active }),
			it("&Run script against document", "WorkspaceRun"),
			it("&Clear output", "WorkspaceClearOutput"),
			sep,
			it("&New script...", "WorkspaceNewScript"),
			it("&Open script...", "WorkspaceOpenScript"),
			it("&Save script", "WorkspaceSaveScript"),
			it("E&xamples...", "WorkspaceExamples"),
			sep,
			it("Run JavaScript &file...", "RunScript"),
			it("&Evaluate JavaScript...", "EvalJS"),
			it("Edit &init.js", "EditInitScript"),
			it("Reloa&d startup scripts", "ReloadScripts"),
		}},
		{Title: "&Print", Items: []*MenuItem{
			it("Print &file", "PrintFile"),
			it("Print &block", "PrintBlock"),
			it("&Set print command...", "PrintSetup"),
			it("Insert form feed", "FormFeed"),
		}},
		{Title: "M&isc", Items: []*MenuItem{
			chk("&Insert mode", "ToggleInsert", func() bool { return e.Opt.Insert }),
			chk("Auto in&dent", "ToggleIndent", func() bool { return e.Opt.AutoIndent }),
			chk("&Word wrap", "ToggleWordWrap", func() bool { return e.Opt.WordWrap }),
			chk("Line &numbers", "ToggleLineNumbers", func() bool { return e.Opt.LineNumbers }),
			chk("&VS Code keys", "ToggleKeymap", func() bool { return e.vscode() }),
			chk("Mo&use", "ToggleMouse", func() bool { return e.Opt.Mouse }),
			chk("&Expand tabs", "ToggleTabsExpand", func() bool { return e.Opt.ExpandTabs }),
			it("&Right margin...", "SetRightMargin"),
			it("&Left margin...", "SetLeftMargin"),
			it("&Tab width...", "SetTabWidth"),
			it("Settin&gs...", "Settings"),
			sep,
			it("&Shell", "Shell"),
			it("E&xecute command...", "DosCommand"),
			it("Show entry s&creen", "ShowEntryScreen"),
			it("List c&ommands", "ListCommands"),
		}},
		{Title: "&Quit", Items: []*MenuItem{
			it("&Exit", "Exit"),
			it("&Save all and exit", "SaveAllAndExit"),
			it("&Quit file", "QuitFile"),
			it("Save and quit &file", "SaveAndQuitFile"),
		}},
		{Title: "&Help", Items: []*MenuItem{
			it("&Help", "Help"),
			it("List c&ommands", "ListCommands"),
			sep,
			it("&What's new in "+Version, "WhatsNew"),
			it("&About KooperEdit", "About"),
		}},
	}
}

func cmdHelp(e *Editor) {
	sections := helpSections
	allKeys := func(cmd string) string {
		var ks []string
		for k, b := range e.keymap {
			if b.Fn == nil && strings.EqualFold(b.Cmd, cmd) {
				ks = append(ks, k)
			}
		}
		sort.Slice(ks, func(i, j int) bool {
			if keyRank(ks[i]) != keyRank(ks[j]) {
				return keyRank(ks[i]) < keyRank(ks[j])
			}
			return ks[i] < ks[j]
		})
		return strings.Join(ks, ", ")
	}
	lines := []string{
		"KooperEdit {" + VersionString() + "} — a QEdit style text editor. Press {Esc} for the pull down menus.",
		"Help → {What's new} lists the changes in this version; Help → {About} shows build details.",
		"Keyboard layout: {" + e.Opt.Keymap + "}  (switch in Misc menu or Settings).  Right-click for a context menu.",
		"Placemarks: {Ctrl-K 0-9} set, {Ctrl-Q 0-9} go to.",
		"Find options: {B}ack {G}lobal {L}ocal {I}gnore-case {W}ords {N}o-prompt rege{X}.",
		"",
	}
	for _, s := range sections {
		lines = append(lines, "── "+s.title+" "+strings.Repeat("─", max(0, 60-len(s.title))))
		for _, c := range s.cmds {
			cm := e.commands[strings.ToLower(c)]
			if cm == nil {
				continue
			}
			lines = append(lines, fmt.Sprintf("  {%-28s} %s", allKeys(c), cm.Desc))
		}
		lines = append(lines, "")
	}
	// Script-defined bindings
	var custom []string
	for k, b := range e.keymap {
		if b.Fn != nil {
			custom = append(custom, fmt.Sprintf("  {%-28s} (script)", k))
		}
	}
	for k := range e.macros {
		custom = append(custom, fmt.Sprintf("  {%-28s} (keyboard macro)", k))
	}
	if len(custom) > 0 {
		sort.Strings(custom)
		lines = append(lines, "── Script & Macro Keys "+strings.Repeat("─", 40))
		lines = append(lines, custom...)
	}
	e.ShowText("Help", lines)
}

// helpSections groups commands for the help screen and the generated
// command reference.
var helpSections = []struct {
	title string
	cmds  []string
}{
	{"Cursor Movement", []string{"CursorUp", "CursorDown", "CursorLeft", "CursorRight", "WordLeft", "WordRight",
		"BegLine", "EndLine", "PageUp", "PageDown", "BegFile", "EndFile", "TopOfScreen", "BottomOfScreen",
		"ScrollUp", "ScrollDown", "GotoLine", "PrevPosition", "MatchPairs"}},
	{"Editing", []string{"ToggleInsert", "ToggleLineNumbers", "CReturn", "Backspace", "DelChar", "DelLine", "DelToEol", "DelRtWord",
		"DelLtWord", "AddLine", "SplitLine", "JoinLine", "DupLine", "UnKill", "RestoreLine", "Undo", "Redo",
		"Literal", "WrapPara", "CenterLine", "UpperCase", "LowerCase", "FlipCase", "AsciiChart"}},
	{"Blocks", []string{"MarkCharacter", "MarkLine", "MarkColumn", "MarkBlockBegin", "MarkBlockEnd", "MarkWord",
		"UnmarkBlock", "CopyBlock", "MoveBlock", "DeleteBlock", "FillBlock", "ShiftLeft", "ShiftRight",
		"Copy", "Cut", "Paste", "PasteOver", "WriteBlock", "ReadBlock", "GotoBlockBeg", "GotoBlockEnd"}},
	{"Selection (Shift+movement, mouse drag)", []string{"SelectLeft", "SelectRight", "SelectUp", "SelectDown",
		"SelectHome", "SelectEnd", "SelectWordLeft", "SelectWordRight", "SelectAll", "SelectLine", "SelectWordNext",
		"MoveLineUp", "MoveLineDown", "CopyLineUp", "CopyLineDown", "ToggleComment", "IndentOrTab", "Outdent"}},
	{"Search", []string{"Find", "QuickFind", "FindReplace", "QuickReplace", "RepeatFind", "RepeatFindBack", "IncrementalSearch"}},
	{"Files", []string{"EditFile", "QuickOpen", "NewFile", "NextFile", "PrevFile", "ListFiles", "SaveFile", "SaveAs", "ChangeFilename",
		"SaveAndQuitFile", "QuitFile", "Exit"}},
	{"Windows", []string{"HorizontalWindow", "NextWindow", "PrevWindow", "ZoomWindow", "CloseWindow", "OneWindow",
		"GrowWindow", "ShrinkWindow"}},
	{"Macros & Scripting", []string{"MacroRecord", "MacroPlay", "ScriptWorkspace", "WorkspaceRun",
		"WorkspaceExamples", "EvalJS", "RunScript", "ExecCommand"}},
	{"Misc", []string{"EscMenu", "EscClear", "MainMenu", "ListCommands", "ToggleKeymap", "ToggleMouse", "ToggleLineNumbers", "Shell", "DosCommand", "ShowEntryScreen", "Settings"}},
	{"Help", []string{"Help", "WhatsNew", "About"}},
}
