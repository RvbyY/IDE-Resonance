package main

import (
	"os"
	"path/filepath"
	"testing"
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
