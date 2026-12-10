package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestOpenSelectedPresetFocusesEditorForNewLines(t *testing.T) {
	m := initialModel()
	m.showList = true

	next, _ := m.OpenSelectedPreset()
	got := next.(model)
	if got.editor.focus != focusEditor {
		t.Fatal("expected opening a preset to focus the editor")
	}

	index := got.editor.editorIndex
	before := got.editor.inputs[index].Value()
	updated, _ := got.editor.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	after := updated.(EditorModel).inputs[index].Value()
	if strings.Count(after, "\n") != strings.Count(before, "\n")+1 {
		t.Fatalf("Enter did not insert a newline: before %q, after %q", before, after)
	}
}

func TestOpeningFileAllowsInsertingNewLines(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "main.go")
	if err := os.WriteFile(filename, []byte("package main"), 0600); err != nil {
		t.Fatal(err)
	}

	m := initialModel()
	m.editor.files = []string{filename}
	m.editor.focus = focusFiles
	m.editorOpen = true
	next, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("expected selecting a file to return an open command")
	}
	next, _ = next.(model).Update(cmd())
	opened := next.(model)

	before := opened.editor.inputs[opened.editor.editorIndex].Value()
	next, _ = opened.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	after := next.(model).editor.inputs[opened.editor.editorIndex].Value()
	if strings.Count(after, "\n") != strings.Count(before, "\n")+1 {
		t.Fatalf("Enter did not insert a newline: before %q, after %q", before, after)
	}
}

func TestOpenFileFocusesEditorForNewLines(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "main.go")
	if err := os.WriteFile(filename, []byte("package main"), 0600); err != nil {
		t.Fatal(err)
	}

	m := initialModel()
	next, _ := m.OpenFile(filename)
	got := next.(model)
	if got.editor.focus != focusEditor {
		t.Fatal("expected opening a file to focus the editor")
	}

	updated, _ := got.editor.Update(openFileCmd(filename)())
	editor := updated.(EditorModel)
	before := editor.inputs[editor.editorIndex].Value()
	updated, _ = editor.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	after := updated.(EditorModel).inputs[editor.editorIndex].Value()
	if strings.Count(after, "\n") != strings.Count(before, "\n")+1 {
		t.Fatalf("Enter did not insert a newline: before %q, after %q", before, after)
	}
}

func TestSelectingAnotherFileAfterLeavingEditorAllowsNewLines(t *testing.T) {
	first := filepath.Join(t.TempDir(), "first.go")
	second := filepath.Join(t.TempDir(), "main.go")
	for path, content := range map[string]string{
		first:  "package first",
		second: "package main",
	} {
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}

	m := newModel()
	m.files = []string{first, second}
	m.focus = focusFiles
	next, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = next.(EditorModel)
	next, _ = m.Update(cmd())
	m = next.(EditorModel)

	m.KeymapFiles(nil)
	m.KeymapFiles(nil)
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	m = next.(EditorModel)
	next, cmd = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = next.(EditorModel)
	if cmd == nil {
		t.Fatal("expected selecting the second file to return an open command")
	}
	next, _ = m.Update(cmd())
	m = next.(EditorModel)

	before := m.inputs[m.editorIndex].Value()
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	after := next.(EditorModel).inputs[m.editorIndex].Value()
	if strings.Count(after, "\n") != strings.Count(before, "\n")+1 {
		t.Fatalf("Enter did not insert a newline after switching files: before %q, after %q", before, after)
	}
}

func TestMicroPresetAllowsNewLinesAfterSelectingFile(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "main.go")
	content := strings.Repeat("package main\n", 120)
	if err := os.WriteFile(filename, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	m := newModel()
	m.files = []string{filename}
	m.applyShortcutPreset("Micro")
	m.focus = focusEditor
	m.inputs[m.editorIndex].Focus()

	for range 2 {
		next, _ := m.Update(tea.KeyPressMsg{Code: 'o', Mod: tea.ModCtrl})
		m = next.(EditorModel)
	}
	if m.focus != focusFiles {
		t.Fatal("expected Ctrl+O to focus the file pane")
	}
	next, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = next.(EditorModel)
	if cmd == nil {
		t.Fatal("expected selecting main.go to return an open command")
	}
	next, _ = m.Update(cmd())
	m = next.(EditorModel)

	before := m.inputs[m.editorIndex].Value()
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	after := next.(EditorModel).inputs[m.editorIndex].Value()
	if strings.Count(after, "\n") != strings.Count(before, "\n")+1 {
		t.Fatalf("Enter did not insert a newline after selecting main.go: before %q, after %q", before, after)
	}
}
