package main

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestPresetUndoRedoShortcuts(t *testing.T) {
	tests := []struct {
		preset string
		undo   tea.KeyPressMsg
		redo   tea.KeyPressMsg
	}{
		{"Default", tea.KeyPressMsg{Code: 'z', Mod: tea.ModCtrl}, tea.KeyPressMsg{Code: 'y', Mod: tea.ModCtrl}},
		{"Nano", tea.KeyPressMsg{Code: 'u', Mod: tea.ModAlt}, tea.KeyPressMsg{Code: 'e', Mod: tea.ModAlt}},
		{"Vim", tea.KeyPressMsg{Code: 'z', Mod: tea.ModCtrl}, tea.KeyPressMsg{Code: 'r', Mod: tea.ModCtrl}},
		{"Emacs", tea.KeyPressMsg{Code: '/', Mod: tea.ModCtrl}, tea.KeyPressMsg{Code: 'z', Mod: tea.ModCtrl | tea.ModShift}},
		{"Sublime", tea.KeyPressMsg{Code: 'z', Mod: tea.ModCtrl}, tea.KeyPressMsg{Code: 'y', Mod: tea.ModCtrl}},
		{"Micro", tea.KeyPressMsg{Code: 'z', Mod: tea.ModCtrl}, tea.KeyPressMsg{Code: 'y', Mod: tea.ModCtrl}},
		{"Vscode", tea.KeyPressMsg{Code: 'z', Mod: tea.ModCtrl}, tea.KeyPressMsg{Code: 'z', Mod: tea.ModCtrl | tea.ModShift}},
	}

	for _, tt := range tests {
		t.Run(tt.preset, func(t *testing.T) {
			m := newModel()
			m.focus = focusEditor
			m.inputs[0].Focus()
			if tt.preset == "Default" {
				m.applyShortcutPreset("")
			} else {
				m.applyShortcutPreset(tt.preset)
			}

			for _, char := range "abc" {
				m = updateEditorKey(m, tea.KeyPressMsg{Code: char, Text: string(char)})
			}
			m = updateEditorKey(m, tt.undo)
			if got := m.inputs[0].Value(); got != "" {
				t.Fatalf("value after undo = %q, want empty", got)
			}
			if m.dirty[0] {
				t.Fatal("undoing back to the saved value should clear the modified state")
			}

			m = updateEditorKey(m, tt.redo)
			if got := m.inputs[0].Value(); got != "abc" {
				t.Fatalf("value after redo = %q, want abc", got)
			}
			if tt.preset == "Vscode" {
				m = updateEditorKey(m, tt.undo)
				m = updateEditorKey(m, tea.KeyPressMsg{Code: 'y', Mod: tea.ModCtrl})
				if got := m.inputs[0].Value(); got != "abc" {
					t.Fatalf("value after Ctrl+Y redo = %q, want abc", got)
				}
			}
		})
	}
}

func TestEditorUndoRestoresCursorPosition(t *testing.T) {
	m := newModel()
	m.focus = focusEditor
	m.inputs[0].SetValue("one\ntwo")
	m.caches[0].Contents = "one\ntwo"
	m.inputs[0].CursorDown()
	m.inputs[0].SetCursorColumn(1)
	m.applyShortcutPreset("Vscode")

	m = updateEditorKey(m, tea.KeyPressMsg{Code: 'x', Text: "x"})
	m = updateEditorKey(m, tea.KeyPressMsg{Code: 'z', Mod: tea.ModCtrl})
	if got := m.inputs[0].Value(); got != "one\ntwo" {
		t.Fatalf("value after undo = %q, want original content", got)
	}
	if gotLine, gotColumn := m.inputs[0].Line(), m.inputs[0].Column(); gotLine != 1 || gotColumn != 1 {
		t.Fatalf("cursor after undo = (%d, %d), want (1, 1)", gotLine, gotColumn)
	}
	if m.dirty[0] {
		t.Fatal("undoing back to the saved value should clear the modified state")
	}
}

func updateEditorKey(m EditorModel, msg tea.KeyPressMsg) EditorModel {
	updated, _ := m.Update(msg)
	return updated.(EditorModel)
}
