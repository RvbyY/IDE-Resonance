package main

import (
	"fmt"

	"charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"
	"github.com/atotto/clipboard"
)

type clipboardAction string

const (
	clipboardCopy  clipboardAction = "copy"
	clipboardCut   clipboardAction = "cut"
	clipboardPaste clipboardAction = "paste"
)

type clipboardResultMsg struct {
	action      clipboardAction
	editorIndex int
	text        string
	document    string
	start       textarea.Position
	end         textarea.Position
	err         error
}

func (m *EditorModel) copySelection() tea.Cmd {
	if m.focus != focusEditor || !m.validEditorIndex(m.editorIndex) {
		return nil
	}
	text := m.inputs[m.editorIndex].SelectedText()
	if text == "" {
		return nil
	}

	return func() tea.Msg {
		return clipboardResultMsg{
			action: clipboardCopy,
			err:    clipboard.WriteAll(text),
		}
	}
}

func (m *EditorModel) cutSelection() tea.Cmd {
	if m.focus != focusEditor || !m.validEditorIndex(m.editorIndex) {
		return nil
	}
	input := m.inputs[m.editorIndex]
	start, end, selected := input.Selection()
	if !selected {
		return nil
	}

	result := clipboardResultMsg{
		action:      clipboardCut,
		editorIndex: m.editorIndex,
		text:        input.SelectedText(),
		document:    input.Value(),
		start:       start,
		end:         end,
	}
	return func() tea.Msg {
		result.err = clipboard.WriteAll(result.text)
		return result
	}
}

func (m *EditorModel) pasteFromClipboard() tea.Cmd {
	if m.focus != focusEditor || !m.validEditorIndex(m.editorIndex) {
		return nil
	}
	editorIndex := m.editorIndex
	return func() tea.Msg {
		text, err := clipboard.ReadAll()
		return clipboardResultMsg{
			action:      clipboardPaste,
			editorIndex: editorIndex,
			text:        text,
			err:         err,
		}
	}
}

func (m EditorModel) handleClipboardResult(msg clipboardResultMsg) (tea.Model, tea.Cmd) {
	if msg.err != nil {
		m.status = fmt.Sprintf("%s failed: %v", msg.action, msg.err)
		return m, nil
	}

	switch msg.action {
	case clipboardCopy:
		m.status = "Copied selection"
	case clipboardCut:
		if !m.validEditorIndex(msg.editorIndex) {
			m.status = "Cut cancelled: editor no longer exists"
			return m, nil
		}
		input := m.inputs[msg.editorIndex]
		start, end, selected := input.Selection()
		if !selected || start != msg.start || end != msg.end ||
			input.SelectedText() != msg.text || input.Value() != msg.document {
			m.status = "Cut cancelled: selection changed"
			return m, nil
		}
		before := input.Value()
		cmd := m.updateEditorInput(msg.editorIndex, tea.KeyPressMsg{Code: tea.KeyBackspace}, true)
		if m.inputs[msg.editorIndex].Value() != before {
			m.status = "Cut selection"
		}
		return m, cmd
	case clipboardPaste:
		if !m.validEditorIndex(msg.editorIndex) {
			m.status = "Paste cancelled: editor no longer exists"
			return m, nil
		}
		cmd := m.updateEditorInput(msg.editorIndex, tea.PasteMsg{Content: msg.text}, true)
		if msg.text != "" {
			m.status = "Pasted from clipboard"
		}
		return m, cmd
	}

	return m, nil
}

func (m EditorModel) validEditorIndex(index int) bool {
	return index >= 0 && index < len(m.inputs) && index < len(m.histories)
}
