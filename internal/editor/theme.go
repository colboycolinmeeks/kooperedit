// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package editor

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/gdamore/tcell/v2"
)

// Theme holds every color used on screen. The defaults mimic QEdit's classic
// DOS look: white text on a blue background, with white-on-green highlights.
type Theme struct {
	Text         tcell.Style
	Block        tcell.Style
	EOF          tcell.Style
	LineNumber   tcell.Style
	Status       tcell.Style
	StatusDim    tcell.Style
	Message      tcell.Style
	Error        tcell.Style
	MenuBar      tcell.Style
	MenuHot      tcell.Style
	Menu         tcell.Style
	MenuItemHot  tcell.Style
	MenuSel      tcell.Style
	MenuSelHot   tcell.Style
	MenuDisabled tcell.Style
	Box          tcell.Style
	BoxTitle     tcell.Style
	Input        tcell.Style
	Help         tcell.Style
	HelpKey      tcell.Style
}

func st(fg, bg tcell.Color) tcell.Style {
	return tcell.StyleDefault.Foreground(fg).Background(bg)
}

func DefaultTheme() Theme {
	// Colors come from the fixed part of the 256-colour palette (16-255),
	// which terminal colour schemes don't remap. The basic 16 colours (and
	// RGB values, on terminals without true-colour support) get mapped to the
	// user's scheme, where "white" is often grey and "blue" a dull navy.
	white, blue, green, cyan := fixedColor("white"), fixedColor("blue"), fixedColor("green"), fixedColor("cyan")
	black, yellow, maroon := fixedColor("black"), fixedColor("yellow"), fixedColor("maroon")
	gray, silver := fixedColor("gray"), fixedColor("silver")
	return Theme{
		Text:         st(white, blue),
		Block:        st(white, green).Bold(true),
		EOF:          st(white, blue),
		LineNumber:   st(fixedColor("lightcyan"), blue),
		Status:       st(black, cyan),
		StatusDim:    st(silver, gray),
		Message:      st(white, blue).Bold(true),
		Error:        st(white, maroon).Bold(true),
		MenuBar:      st(black, cyan),
		MenuHot:      st(maroon, cyan),
		Menu:         st(white, blue),
		MenuItemHot:  st(yellow, blue).Bold(true),
		MenuSel:      st(white, green).Bold(true),
		MenuSelHot:   st(yellow, green).Bold(true),
		MenuDisabled: st(gray, blue),
		Box:          st(white, blue),
		BoxTitle:     st(yellow, blue).Bold(true),
		Input:        st(white, green).Bold(true),
		Help:         st(white, blue),
		HelpKey:      st(yellow, blue).Bold(true),
	}
}

func (t *Theme) fieldByName(name string) *tcell.Style {
	m := map[string]*tcell.Style{
		"text": &t.Text, "block": &t.Block, "eof": &t.EOF, "linenumber": &t.LineNumber, "status": &t.Status,
		"statusdim": &t.StatusDim, "message": &t.Message, "error": &t.Error,
		"menubar": &t.MenuBar, "menuhot": &t.MenuHot, "menu": &t.Menu, "menuitemhot": &t.MenuItemHot, "menusel": &t.MenuSel,
		"menuselhot": &t.MenuSelHot, "menudisabled": &t.MenuDisabled, "box": &t.Box,
		"boxtitle": &t.BoxTitle, "input": &t.Input, "help": &t.Help, "helpkey": &t.HelpKey,
	}
	return m[strings.ToLower(name)]
}

func ThemeElements() []string {
	l := []string{"text", "block", "eof", "linenumber", "status", "statusdim", "message", "error", "menubar",
		"menuhot", "menu", "menuitemhot", "menusel", "menuselhot", "menudisabled", "box", "boxtitle", "input",
		"help", "helpkey"}
	sort.Strings(l)
	return l
}

// SetColor sets an element's colors by name, e.g. ("text", "white", "navy").
// Colors may be names ("navy", "green", "yellow") or "#rrggbb".
func (t *Theme) SetColor(element, fg, bg string, bold bool) error {
	p := t.fieldByName(element)
	if p == nil {
		return fmt.Errorf("unknown theme element %q (have: %s)", element, strings.Join(ThemeElements(), ", "))
	}
	f, b := parseColor(fg), parseColor(bg)
	if f == tcell.ColorDefault && fg != "default" && fg != "" {
		return fmt.Errorf("unknown color %q", fg)
	}
	if b == tcell.ColorDefault && bg != "default" && bg != "" {
		return fmt.Errorf("unknown color %q", bg)
	}
	*p = st(f, b).Bold(bold)
	return nil
}

// fixedPalette maps common colour names to fixed 256-colour palette entries.
var fixedPalette = map[string]int{
	"black": 16, "white": 231, "blue": 21, "navy": 19, "green": 28, "lime": 46,
	"cyan": 30, "teal": 30, "lightcyan": 123, "red": 196, "maroon": 88,
	"yellow": 227, "olive": 100, "magenta": 201, "purple": 90, "gray": 244,
	"grey": 244, "silver": 250, "lightgray": 250, "lightgrey": 250, "darkgray": 240,
	"orange": 208, "brightwhite": 231, "lightblue": 75,
}

func fixedColor(name string) tcell.Color {
	return tcell.PaletteColor(fixedPalette[name])
}

// parseColor accepts a name from fixedPalette, "#rrggbb", "colorN"/a number
// (palette index) or any tcell colour name.
func parseColor(s string) tcell.Color {
	l := strings.ToLower(strings.TrimSpace(s))
	if i, ok := fixedPalette[l]; ok {
		return tcell.PaletteColor(i)
	}
	if n, err := strconv.Atoi(strings.TrimPrefix(l, "color")); err == nil && n >= 0 && n < 256 {
		return tcell.PaletteColor(n)
	}
	return tcell.GetColor(l)
}
