package main

import "charm.land/bubbles/v2/textarea"

const (
	maxEditorHistory      = 50
	maxEditorHistoryBytes = 4 << 20
)

type editorSnapshot struct {
	value  string
	line   int
	column int
}

type editorHistory struct {
	undo    []editorSnapshot
	redo    []editorSnapshot
	grouped bool
}

func snapshotEditor(input textarea.Model) editorSnapshot {
	return editorSnapshot{
		value:  input.Value(),
		line:   input.Line(),
		column: input.Column(),
	}
}

func restoreEditorSnapshot(input *textarea.Model, snapshot editorSnapshot) {
	input.SetValue(snapshot.value)
	for line := 0; line < snapshot.line; line++ {
		input.CursorDown()
	}
	input.SetCursorColumn(snapshot.column)
}

func pushEditorSnapshot(history []editorSnapshot, snapshot editorSnapshot) []editorSnapshot {
	history = append(history, snapshot)
	totalBytes := 0
	for _, entry := range history {
		totalBytes += len(entry.value)
	}
	for len(history) > 1 && (len(history) > maxEditorHistory || totalBytes > maxEditorHistoryBytes) {
		totalBytes -= len(history[0].value)
		copy(history, history[1:])
		history[len(history)-1] = editorSnapshot{}
		history = history[:len(history)-1]
	}
	return history
}

func (m *EditorModel) clearHistory(index int) {
	if index >= 0 && index < len(m.histories) {
		m.histories[index] = editorHistory{}
	}
}

func (m *EditorModel) endHistoryGroup(index int) {
	if index >= 0 && index < len(m.histories) {
		m.histories[index].grouped = false
	}
}

func (m *EditorModel) updateDirtyAfterHistory(index int) {
	m.ensureDirtyState()
	if index >= len(m.caches) {
		m.dirty[index] = true
		return
	}
	m.dirty[index] = m.inputs[index].Value() != m.caches[index].Contents
}

func (m *EditorModel) undoEditor() bool {
	index := m.editorIndex
	if index < 0 || index >= len(m.inputs) || index >= len(m.histories) {
		return false
	}

	history := &m.histories[index]
	history.grouped = false
	if len(history.undo) == 0 {
		return false
	}

	current := snapshotEditor(m.inputs[index])
	last := len(history.undo) - 1
	target := history.undo[last]
	history.undo[last] = editorSnapshot{}
	history.undo = history.undo[:last]
	history.redo = pushEditorSnapshot(history.redo, current)
	restoreEditorSnapshot(&m.inputs[index], target)
	m.updateDirtyAfterHistory(index)
	return true
}

func (m *EditorModel) redoEditor() bool {
	index := m.editorIndex
	if index < 0 || index >= len(m.inputs) || index >= len(m.histories) {
		return false
	}

	history := &m.histories[index]
	history.grouped = false
	if len(history.redo) == 0 {
		return false
	}

	current := snapshotEditor(m.inputs[index])
	last := len(history.redo) - 1
	target := history.redo[last]
	history.redo[last] = editorSnapshot{}
	history.redo = history.redo[:last]
	history.undo = pushEditorSnapshot(history.undo, current)
	restoreEditorSnapshot(&m.inputs[index], target)
	m.updateDirtyAfterHistory(index)
	return true
}
