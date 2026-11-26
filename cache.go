package main

import (
	"os"
	"path/filepath"
	"time"
)

type cacheEntry struct {
	ID 			string
	Path 		string
	CachePath 	string
	Contents	string
	Dirty		bool
	UpdatedAt 	time.Time
}

func initCache() cacheEntry {
	return cacheEntry{
		ID: "",
		Path: "",
		CachePath: "",
		Contents: "",
		Dirty: false,
		UpdatedAt: time.Now(),
	}
}

func openFileForEditing(originalPath string) (*cacheEntry, error) {
	data, err := os.ReadFile(originalPath)

	if err != nil {
		return nil, err
	}
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}
	cacheDir = filepath.Join(cacheDir, "Resonance")
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		return nil, err
	}
	cachePath := filepath.Join(cacheDir, "session.txt")
	if err := os.WriteFile(cachePath, data, 0644); err != nil {
		return nil, err
	}
	return &cacheEntry{
		Path: originalPath,
		CachePath: cachePath,
		Contents: string(data),
		Dirty: false,
		UpdatedAt: time.Now(),
	}, nil
}

// func saveCacheCmd(path string, contents []byte) tea.Cmd {
// 	return func() tea.Msg {
// 		err := os.WriteFile(path, contents, 0644)
// 		if err != nil {
// 			return cacheSaveErrorMsg{err: err}
// 		}
// 		return cacheSavedMsg{}
// 	}
// }

func saveOriginal(entry *cacheEntry) error {
	tmp, err := os.CreateTemp(filepath.Dir(entry.Path), ".resonance-*")

	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write([]byte(entry.Contents)); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), entry.Path); err != nil {
		return err
	}
	entry.Dirty = false
	entry.UpdatedAt = time.Now()
	return nil
}