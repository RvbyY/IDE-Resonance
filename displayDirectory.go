package main

import (
	"os"
	"path/filepath"
	"strings"
)

func listFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	files := make([]string, 0, len(entries)+1)
	cleanDir := filepath.Clean(dir)
	if filepath.Dir(cleanDir) != cleanDir {
		files = append(files, ".."+string(filepath.Separator))
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() {
			name += string(filepath.Separator)
		}
		files = append(files, name)
	}

	return files, nil
}

func isDirectoryEntry(entry string) bool {
	return strings.HasSuffix(entry, string(filepath.Separator))
}

func entryPath(currentDir, entry string) string {
	name := strings.TrimSuffix(entry, string(filepath.Separator))
	if filepath.IsAbs(name) {
		return filepath.Clean(name)
	}
	return filepath.Join(currentDir, name)
}
