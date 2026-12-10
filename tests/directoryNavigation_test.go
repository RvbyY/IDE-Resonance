package main

import (
	"os"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestListFilesIncludesDirectoriesAndParent(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "child"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "example.txt"), []byte("content"), 0644); err != nil {
		t.Fatal(err)
	}

	entries, err := listFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{
		".." + string(filepath.Separator):    false,
		"child" + string(filepath.Separator): false,
		"example.txt":                        false,
	}
	for _, entry := range entries {
		if _, ok := want[entry]; ok {
			want[entry] = true
		}
	}
	for entry, found := range want {
		if !found {
			t.Errorf("directory listing does not contain %q: %v", entry, entries)
		}
	}
}

func TestSelectingDirectoryShowsItsContents(t *testing.T) {
	root := t.TempDir()
	child := filepath.Join(root, "child")
	if err := os.Mkdir(child, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(child, "inside.txt"), []byte("content"), 0644); err != nil {
		t.Fatal(err)
	}

	m := newModel()
	m.currentDir = root
	m.files, _ = listFiles(root)
	for i, entry := range m.files {
		if entry == "child"+string(filepath.Separator) {
			m.fileIndex = i
			break
		}
	}

	updated, cmd := m.selectFile()
	editor := updated.(EditorModel)
	if cmd != nil {
		t.Fatal("entering a directory should not open a file command")
	}
	if editor.currentDir != child {
		t.Fatalf("current directory = %q, want %q", editor.currentDir, child)
	}
	if len(editor.files) != 2 || editor.files[1] != "inside.txt" {
		t.Fatalf("directory contents = %v, want parent and inside.txt", editor.files)
	}
	if editor.focus != focusFiles {
		t.Fatal("entering a directory should keep focus in the files pane")
	}

	editor.fileIndex = 0
	parent, _ := editor.selectFile()
	if got := parent.(EditorModel).currentDir; got != root {
		t.Fatalf("parent directory = %q, want %q", got, root)
	}
}

func TestClickingDirectoryNavigatesIntoIt(t *testing.T) {
	root := t.TempDir()
	child := filepath.Join(root, "child")
	if err := os.Mkdir(child, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(child, "inside.txt"), []byte("content"), 0644); err != nil {
		t.Fatal(err)
	}

	m := newModel()
	m.currentDir = root
	m.files, _ = listFiles(root)
	m.showFiles = true
	m.focus = focusFiles
	m.width, m.height = 100, 30
	m.sizeInputs()
	if got := m.View().MouseMode; got != tea.MouseModeCellMotion {
		t.Fatalf("mouse mode = %v, want cell motion", got)
	}

	index := -1
	for i, entry := range m.files {
		if entry == "child"+string(filepath.Separator) {
			index = i
			break
		}
	}
	if index < 0 {
		t.Fatal("test directory missing from file list")
	}

	updated, cmd := m.Update(tea.MouseClickMsg{
		X:      1,
		Y:      fileListStartRow + index,
		Button: tea.MouseLeft,
	})
	editor := updated.(EditorModel)
	if cmd != nil {
		t.Fatal("clicking a directory should not open a file command")
	}
	if editor.currentDir != child {
		t.Fatalf("current directory = %q, want %q", editor.currentDir, child)
	}
	if len(editor.files) != 2 || editor.files[1] != "inside.txt" {
		t.Fatalf("directory contents = %v, want parent and inside.txt", editor.files)
	}
}
