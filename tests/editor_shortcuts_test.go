package main

import (
	"testing"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
)

func TestCtrlNAddsEditorWithEveryPreset(t *testing.T) {
	presets := []string{"", "Nano", "Vim", "Emacs", "Sublime", "Micro", "Vscode"}
	focusAreas := []focusArea{focusEditor, focusFiles}

	for _, preset := range presets {
		for _, focus := range focusAreas {
			t.Run(preset+"/"+focusName(focus), func(t *testing.T) {
				m := newModel()
				m.focus = focus
				if preset != "" {
					m.applyShortcutPreset(preset)
				}

				updated, _ := m.Update(tea.KeyPressMsg{Code: 'n', Mod: tea.ModCtrl})
				editor := updated.(EditorModel)
				if got := len(editor.inputs); got != initialInputs+1 {
					t.Fatalf("editor count = %d, want %d", got, initialInputs+1)
				}
				if got := len(editor.histories); got != len(editor.inputs) {
					t.Fatalf("history count = %d, want %d", got, len(editor.inputs))
				}
			})
		}
	}
}

func focusName(focus focusArea) string {
	if focus == focusEditor {
		return "editor-focused"
	}
	return "files-focused"
}

func TestClipboardShortcutsByPreset(t *testing.T) {
	tests := []struct {
		preset string
		copy   string
		cut    string
		paste  string
	}{
		{"Nano", "alt+6", "ctrl+k", "ctrl+u"},
		{"Vim", "ctrl+shift+c", "ctrl+shift+x", "ctrl+shift+v"},
		{"Emacs", "alt+w", "ctrl+w", "ctrl+y"},
		{"Sublime", "ctrl+shift+c", "ctrl+x", "ctrl+v"},
		{"Micro", "ctrl+shift+c", "ctrl+x", "ctrl+v"},
		{"Vscode", "ctrl+shift+c", "ctrl+x", "ctrl+v"},
	}

	for _, tt := range tests {
		t.Run(tt.preset, func(t *testing.T) {
			m := newModel()
			m.applyShortcutPreset(tt.preset)

			for _, shortcut := range []struct {
				key, action string
			}{
				{tt.copy, "copy"},
				{tt.cut, "cut"},
				{tt.paste, "paste"},
			} {
				if got, ok := m.presetAction(shortcut.key); !ok || got != shortcut.action {
					t.Errorf("presetAction(%q) = (%q, %t), want (%q, true)", shortcut.key, got, ok, shortcut.action)
				}
			}
		})
	}
}

func TestDefaultClipboardShortcuts(t *testing.T) {
	m := newModel()
	tests := []struct {
		binding *key.Binding
		msg     tea.KeyPressMsg
	}{
		{&m.keymap.copy, tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl | tea.ModShift}},
		{&m.keymap.cut, tea.KeyPressMsg{Code: 'x', Mod: tea.ModCtrl}},
		{&m.keymap.paste, tea.KeyPressMsg{Code: 'v', Mod: tea.ModCtrl}},
	}

	for _, tt := range tests {
		if !key.Matches(tt.msg, *tt.binding) {
			t.Errorf("%q does not match binding %v", tt.msg.String(), tt.binding)
		}
	}
}

func TestCutAndPasteAreUndoableAcrossLines(t *testing.T) {
	const original = "first line\nsecond line"

	t.Run("cut selection", func(t *testing.T) {
		m := newModel()
		m.focus = focusEditor
		m.inputs[0].SetValue(original)
		m.inputs[0].SelectAll()
		start, end, _ := m.inputs[0].Selection()

		updated, _ := m.handleClipboardResult(clipboardResultMsg{
			action:      clipboardCut,
			editorIndex: 0,
			text:        original,
			document:    original,
			start:       start,
			end:         end,
		})
		m = updated.(EditorModel)
		if got := m.inputs[0].Value(); got != "" {
			t.Fatalf("value after cut = %q, want empty", got)
		}
		if !m.undoEditor() {
			t.Fatal("undo after cut returned false")
		}
		if got := m.inputs[0].Value(); got != original {
			t.Fatalf("value after undo = %q, want %q", got, original)
		}
	})

	t.Run("paste text", func(t *testing.T) {
		m := newModel()
		m.focus = focusEditor

		updated, _ := m.handleClipboardResult(clipboardResultMsg{
			action:      clipboardPaste,
			editorIndex: 0,
			text:        original,
		})
		m = updated.(EditorModel)
		if got := m.inputs[0].Value(); got != original {
			t.Fatalf("value after paste = %q, want %q", got, original)
		}
		if !m.undoEditor() {
			t.Fatal("undo after paste returned false")
		}
		if got := m.inputs[0].Value(); got != "" {
			t.Fatalf("value after undo = %q, want empty", got)
		}
	})
}

func TestClipboardResultDoesNotEditDuringSave(t *testing.T) {
	m := newModel()
	m.focus = focusEditor
	m.saving = true

	updated, _ := m.Update(clipboardResultMsg{
		action:      clipboardPaste,
		editorIndex: 0,
		text:        "should not be inserted",
	})
	editor := updated.(EditorModel)
	if got := editor.inputs[0].Value(); got != "" {
		t.Fatalf("value while saving = %q, want empty", got)
	}
	if editor.status != "paste cancelled while saving" {
		t.Fatalf("status = %q, want paste cancellation message", editor.status)
	}
}
