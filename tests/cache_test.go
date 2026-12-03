package main

import (
	"os"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestOpeningFileInAddedEditorStoresMatchingCache(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "second.txt")
	if err := os.WriteFile(filename, []byte("second editor"), 0644); err != nil {
		t.Fatal(err)
	}

	m := newModel()
	m.KeymapAdd(nil)

	updated, _ := m.Update(openFileAtCmd(filename, 1)())
	editor := updated.(EditorModel)

	if got, want := len(editor.caches), len(editor.inputs); got != want {
		t.Fatalf("cache slots = %d, editor panes = %d", got, want)
	}
	if got := editor.caches[1].Path; got != filename {
		t.Fatalf("second cache path = %q, want %q", got, filename)
	}
	if got := editor.inputs[1].Value(); got != "second editor" {
		t.Fatalf("second editor contents = %q, want %q", got, "second editor")
	}
}

func TestOpenFilesUseDistinctCachePaths(t *testing.T) {
	dir := t.TempDir()
	firstPath := filepath.Join(dir, "first.txt")
	secondPath := filepath.Join(dir, "second.txt")
	for _, path := range []string{firstPath, secondPath} {
		if err := os.WriteFile(path, []byte(filepath.Base(path)), 0644); err != nil {
			t.Fatal(err)
		}
	}

	first, err := openFileForEditing(firstPath)
	if err != nil {
		t.Fatal(err)
	}
	second, err := openFileForEditing(secondPath)
	if err != nil {
		t.Fatal(err)
	}
	if first.CachePath == second.CachePath {
		t.Fatalf("cache paths should differ, both were %q", first.CachePath)
	}
}

func TestCtrlSSavesChangedEditorsToTheirOriginalFiles(t *testing.T) {
	firstPath := filepath.Join(t.TempDir(), "first.txt")
	secondPath := filepath.Join(t.TempDir(), "second.txt")
	for _, path := range []string{firstPath, secondPath} {
		if err := os.WriteFile(path, []byte("before"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	m := newModel()
	updated, _ := m.Update(openFileAtCmd(firstPath, 0)())
	m = updated.(EditorModel)
	m.KeymapAdd(nil)
	updated, _ = m.Update(openFileAtCmd(secondPath, 1)())
	m = updated.(EditorModel)

	m.inputs[0].SetValue("first updated")
	m.inputs[1].SetValue("second updated")
	m.focus = focusEditor

	updated, cmd := m.Update(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	if cmd == nil {
		t.Fatal("expected Ctrl+S to start saving")
	}
	savingModel := updated.(EditorModel)
	if !savingModel.saving {
		t.Fatal("expected model to remain in saving state until the command completes")
	}

	updated, _ = savingModel.Update(cmd())
	savedModel := updated.(EditorModel)
	if savedModel.saving {
		t.Fatal("expected saving state to end after the result arrives")
	}
	if got, want := savedModel.status, "Saved 2 file(s)"; got != want {
		t.Fatalf("status = %q, want %q", got, want)
	}
	if got, want := savedModel.caches[0].Contents, "first updated"; got != want {
		t.Errorf("first cached contents = %q, want %q", got, want)
	}
	if got, want := savedModel.caches[1].Contents, "second updated"; got != want {
		t.Errorf("second cached contents = %q, want %q", got, want)
	}

	for path, want := range map[string]string{
		firstPath:  "first updated",
		secondPath: "second updated",
	} {
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want {
			t.Errorf("%s contents = %q, want %q", path, got, want)
		}
	}
}

func TestCtrlSReportsUnsavedEditorWithoutOriginalFile(t *testing.T) {
	m := newModel()
	m.inputs[0].SetValue("unsaved content")
	m.focus = focusEditor

	updated, cmd := m.Update(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	if cmd == nil {
		t.Fatal("expected Ctrl+S to report that there is no original file")
	}

	updated, _ = updated.(EditorModel).Update(cmd())
	editor := updated.(EditorModel)
	if editor.saving {
		t.Fatal("expected saving state to end after the error")
	}
	if editor.status != "editor 1 has no original file to overwrite" {
		t.Fatalf("status = %q, want an error about the missing original file", editor.status)
	}
}
