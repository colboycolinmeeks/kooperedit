// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package editor

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/gdamore/tcell/v2"
)

// Settings are remembered between sessions in settings.json in the config
// directory. init.js runs after they are loaded, so a script can still
// override them.

func SettingsPath() string { return ConfigPath("settings.json") }

// LoadSettings reads settings.json if it exists. Unknown or missing fields
// keep their defaults.
func (e *Editor) LoadSettings() error {
	data, err := os.ReadFile(SettingsPath())
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	opt := e.Opt
	if err := json.Unmarshal(data, &opt); err != nil {
		return err
	}
	if opt.TabWidth < 1 || opt.TabWidth > 32 {
		opt.TabWidth = 8
	}
	keymap := opt.Keymap
	e.Opt = opt
	if keymap == "" {
		keymap = KeymapQEdit
	}
	if err := e.SetKeymap(keymap); err != nil {
		e.SetKeymap(KeymapQEdit)
		return err
	}
	e.applyMouse()
	return nil
}

// SaveSettings writes the current options to settings.json.
func (e *Editor) SaveSettings() error {
	data, err := json.MarshalIndent(e.Opt, "", "  ")
	if err != nil {
		return err
	}
	p := SettingsPath()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, append(data, '\n'), 0o644)
}

// applyMouse turns terminal mouse reporting on or off to match the option.
func (e *Editor) ApplyMouse() { e.applyMouse() }

func (e *Editor) applyMouse() {
	if e.screen == nil {
		return
	}
	if e.Opt.Mouse {
		e.screen.EnableMouse(tcell.MouseMotionEvents)
	} else {
		e.screen.DisableMouse()
	}
}
