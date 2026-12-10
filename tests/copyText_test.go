package main

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestCtrlCCopiesSelection(t *testing.T) {
	tests := []struct {
		preset string
	}{
		{""},
		{"Vim"},
		{"Sublime"},
		{"Micro"},
		{"Vscode"},
	}

	for _, tt := range tests {
		t.Run(tt.preset, func(t *testing.T) {
			m := newModel()
			m.focus = focusEditor
			m.inputs[0].SetValue("selected text")
			m.inputs[0].SelectAll()
			if tt.preset != "" {
				m.applyShortcutPreset(tt.preset)
			}

			updated, cmd := m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
			if cmd == nil {
				t.Fatal("Ctrl+C did not initiate a copy")
			}
			if got := updated.(EditorModel).inputs[0].Value(); got != "selected text" {
				t.Fatalf("copy changed editor contents to %q", got)
			}
		})
	}
}

func TestCtrlCWithoutSelectionRetainsDefaultAction(t *testing.T) {
	m := newModel()
	m.focus = focusEditor

	updated, cmd := m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	if cmd != nil {
		t.Fatal("Ctrl+C without a selection should not start a copy command")
	}
	if _, ok := updated.(EditorModel); !ok {
		t.Fatalf("updated model type = %T, want EditorModel", updated)
	}
}
