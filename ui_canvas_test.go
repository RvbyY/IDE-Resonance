package main

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestCanvasPreservesAdjacentExplorerRows(t *testing.T) {
	m := newModel()
	m.width, m.height = 100, 30
	m.files = []string{"one.go", "two.go"}
	m.sizeInputs()

	content := ansi.Strip(m.View().Content)
	if !strings.Contains(content, "Ln 1, Col 1") {
		t.Fatal("canvas clipped the editor status bar")
	}
	rows := strings.Split(content, "\n")
	for i, row := range rows {
		if strings.TrimSpace(row) != "> one.go" {
			continue
		}
		if i+1 < len(rows) && strings.Contains(rows[i+1], "two.go") {
			return
		}
		t.Fatalf("explorer items are not adjacent:\n%s", content)
	}
	t.Fatalf("first explorer item not found:\n%s", content)
}

func TestEditorAcceptsInputWithCanvasLayout(t *testing.T) {
	editor := newModel()
	editor.width, editor.height = 80, 24
	editor.focus = focusEditor
	editor.inputs[0].Focus()
	editor.sizeInputs()

	updated, _ := editor.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
	if got := updated.(EditorModel).inputs[0].Value(); got != "x" {
		t.Fatalf("editor content = %q, want inserted text", got)
	}
}
