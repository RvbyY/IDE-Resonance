package main

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestPresetShortcutsSwitchEditors(t *testing.T) {
	tests := []struct {
		name string
		keys []tea.KeyPressMsg
	}{
		{"Nano", []tea.KeyPressMsg{{Code: tea.KeyRight, Mod: tea.ModAlt}}},
		{"Vim", []tea.KeyPressMsg{{Code: 'w', Mod: tea.ModCtrl}, {Code: 'l'}}},
		{"Emacs", []tea.KeyPressMsg{{Code: 'x', Mod: tea.ModCtrl}, {Code: 'o'}}},
		{"Sublime", []tea.KeyPressMsg{{Code: '2', Mod: tea.ModCtrl}}},
		{"Micro", []tea.KeyPressMsg{{Code: 'w', Mod: tea.ModCtrl}}},
		{"Vscode", []tea.KeyPressMsg{
			{Code: 'k', Mod: tea.ModCtrl},
			{Code: tea.KeyRight, Mod: tea.ModCtrl},
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newModel()
			m.KeymapAdd(nil)
			m.focus = focusEditor
			m.applyShortcutPreset(tt.name)

			var updated tea.Model = m
			for _, keyMsg := range tt.keys {
				updated, _ = updated.(EditorModel).Update(keyMsg)
			}

			editor := updated.(EditorModel)
			if editor.editorIndex != 1 {
				t.Fatalf("focused editor = %d, want 1", editor.editorIndex)
			}
		})
	}
}

func TestPresetShortcutsCoverEditorControls(t *testing.T) {
	tests := []struct {
		preset string
		action string
		keys   []tea.KeyPressMsg
	}{
		{"Nano", "add", []tea.KeyPressMsg{{Code: 'r', Mod: tea.ModCtrl}}},
		{"Vim", "add", []tea.KeyPressMsg{{Code: 'w', Mod: tea.ModCtrl}, {Code: 's'}}},
		{"Emacs", "add", []tea.KeyPressMsg{{Code: 'x', Mod: tea.ModCtrl}, {Code: '2'}}},
		{"Sublime", "add", []tea.KeyPressMsg{{Code: '2', Mod: tea.ModAlt | tea.ModShift}}},
		{"Micro", "add", []tea.KeyPressMsg{{Code: 't', Mod: tea.ModCtrl}}},
		{"Vscode", "add", []tea.KeyPressMsg{{Code: '\\', Mod: tea.ModCtrl}}},
		{"Nano", "remove", []tea.KeyPressMsg{{Code: 'x', Mod: tea.ModCtrl}}},
		{"Vim", "remove", []tea.KeyPressMsg{{Code: 'w', Mod: tea.ModCtrl}, {Code: 'c'}}},
		{"Emacs", "remove", []tea.KeyPressMsg{{Code: 'x', Mod: tea.ModCtrl}, {Code: '0'}}},
		{"Sublime", "remove", []tea.KeyPressMsg{{Code: 'w', Mod: tea.ModCtrl}}},
		{"Micro", "remove", []tea.KeyPressMsg{{Code: 'q', Mod: tea.ModCtrl}}},
		{"Vscode", "remove", []tea.KeyPressMsg{{Code: 'w', Mod: tea.ModCtrl}}},
		{"Nano", "save", []tea.KeyPressMsg{{Code: 's', Mod: tea.ModCtrl}}},
		{"Vim", "save", []tea.KeyPressMsg{{Code: ':'}, {Code: 'w'}}},
		{"Emacs", "save", []tea.KeyPressMsg{{Code: 'x', Mod: tea.ModCtrl}, {Code: 's', Mod: tea.ModCtrl}}},
		{"Sublime", "save", []tea.KeyPressMsg{{Code: 's', Mod: tea.ModCtrl}}},
		{"Micro", "save", []tea.KeyPressMsg{{Code: 's', Mod: tea.ModCtrl}}},
		{"Vscode", "save", []tea.KeyPressMsg{{Code: 's', Mod: tea.ModCtrl}}},
		{"Nano", "files", []tea.KeyPressMsg{{Code: tea.KeyTab, Mod: tea.ModCtrl}}},
		{"Vim", "files", []tea.KeyPressMsg{{Code: ':'}, {Code: 'e'}}},
		{"Emacs", "files", []tea.KeyPressMsg{{Code: 'x', Mod: tea.ModCtrl}, {Code: 'f', Mod: tea.ModCtrl}}},
		{"Sublime", "files", []tea.KeyPressMsg{{Code: 'k', Mod: tea.ModCtrl}, {Code: 'b', Mod: tea.ModCtrl}}},
		{"Micro", "files", []tea.KeyPressMsg{{Code: 'o', Mod: tea.ModCtrl}}},
		{"Vscode", "files", []tea.KeyPressMsg{{Code: 'e', Mod: tea.ModCtrl | tea.ModShift}}},
	}

	for _, tt := range tests {
		t.Run(tt.preset+"/"+tt.action, func(t *testing.T) {
			m := newModel()
			m.focus = focusEditor
			m.applyShortcutPreset(tt.preset)
			if tt.action == "remove" {
				m.KeymapAdd(nil)
			}

			updated := m
			var cmd tea.Cmd
			for _, keyMsg := range tt.keys {
				result, nextCmd := updated.Update(keyMsg)
				updated = result.(EditorModel)
				if nextCmd != nil {
					cmd = nextCmd
				}
			}

			switch tt.action {
			case "add":
				if len(updated.inputs) != 2 {
					t.Fatalf("editor count = %d, want 2", len(updated.inputs))
				}
			case "remove":
				if len(updated.inputs) != 1 {
					t.Fatalf("editor count = %d, want 1", len(updated.inputs))
				}
			case "save":
				if !updated.saving {
					t.Fatal("expected save shortcut to start saving")
				}
				if cmd == nil {
					t.Fatal("expected save shortcut to return a command")
				}
			case "files":
				if updated.showFiles {
					t.Fatal("expected file pane shortcut to hide the file pane")
				}
			}
		})
	}
}

func TestPresetQuitShortcutsReturnToPresetList(t *testing.T) {
	tests := []struct {
		preset string
		keys   []tea.KeyPressMsg
	}{
		{"Nano", []tea.KeyPressMsg{{Code: tea.KeyEscape}}},
		{"Vim", []tea.KeyPressMsg{{Code: ':'}, {Code: 'q'}}},
		{"Emacs", []tea.KeyPressMsg{{Code: 'x', Mod: tea.ModCtrl}, {Code: 'c', Mod: tea.ModCtrl}}},
		{"Sublime", []tea.KeyPressMsg{{Code: 'q', Mod: tea.ModCtrl}}},
		{"Micro", []tea.KeyPressMsg{{Code: tea.KeyEscape}}},
		{"Vscode", []tea.KeyPressMsg{{Code: tea.KeyF4, Mod: tea.ModAlt}}},
	}

	for _, tt := range tests {
		t.Run(tt.preset, func(t *testing.T) {
			m := newModel()
			m.focus = focusEditor
			m.applyShortcutPreset(tt.preset)

			var cmd tea.Cmd
			for _, keyMsg := range tt.keys {
				updated, nextCmd := m.Update(keyMsg)
				m = updated.(EditorModel)
				if nextCmd != nil {
					cmd = nextCmd
				}
			}

			if cmd == nil {
				t.Fatal("expected quit shortcut to return a command")
			}
			if _, ok := cmd().(quitEditorMsg); !ok {
				t.Fatal("expected quit shortcut to return quitEditorMsg")
			}
		})
	}
}

func TestOpenSelectedPresetAppliesItsShortcutMap(t *testing.T) {
	m := initialModel()
	m.showList = true
	selected := m.list.list.SelectedItem().(item)

	updated, _ := m.OpenSelectedPreset()
	got := updated.(model)
	if got.editor.shortcutPreset != strings.ToLower(selected.title) {
		t.Fatalf("shortcut preset = %q, want %q", got.editor.shortcutPreset, strings.ToLower(selected.title))
	}
	if len(got.editor.presetShortcuts) == 0 {
		t.Fatal("expected opening a preset to configure its shortcuts")
	}
}

func TestQuitEditorMessageReturnsToPresetList(t *testing.T) {
	m := initialModel()
	m.editorOpen = true

	updated, cmd := m.IsEditorOpen(quitEditorMsg{})
	got := updated.(model)
	if got.editorOpen || !got.showList {
		t.Fatal("expected quit message to return to the preset list")
	}
	if cmd != nil {
		t.Fatal("expected returning to the preset list to return no command")
	}
}
