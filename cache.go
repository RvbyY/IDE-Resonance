package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type cacheEntry struct {
	ID        string
	Path      string
	CachePath string
	Contents  string
	Dirty     bool
	UpdatedAt time.Time
}

func initCache() cacheEntry {
	return cacheEntry{
		ID:        "",
		Path:      "",
		CachePath: "",
		Contents:  "",
		Dirty:     false,
		UpdatedAt: time.Now(),
	}
}

func openFileForEditing(originalPath string) (*cacheEntry, error) {
	originalPath, err := filepath.Abs(originalPath)
	if err != nil {
		return nil, err
	}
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
	hash := sha256.Sum256([]byte(originalPath))
	id := hex.EncodeToString(hash[:])
	cachePath := filepath.Join(cacheDir, id+".txt")
	if err := os.WriteFile(cachePath, data, 0644); err != nil {
		return nil, err
	}
	return &cacheEntry{
		ID:        id,
		Path:      originalPath,
		CachePath: cachePath,
		Contents:  string(data),
		Dirty:     false,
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
	if entry == nil {
		return fmt.Errorf("cache entry is nil")
	}
	if entry.Path == "" {
		return fmt.Errorf("original file path is empty")
	}

	contents := []byte(entry.Contents)
	if entry.CachePath != "" {
		if err := writeFileAtomically(entry.CachePath, contents); err != nil {
			return fmt.Errorf("updating cache %q: %w", entry.CachePath, err)
		}
	}
	if err := writeFileAtomically(entry.Path, contents); err != nil {
		return fmt.Errorf("writing original file %q: %w", entry.Path, err)
	}

	entry.Dirty = false
	entry.UpdatedAt = time.Now()
	return nil
}

func writeFileAtomically(path string, contents []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".resonance-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	defer tmp.Close()

	mode := os.FileMode(0644)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		return err
	}
	if _, err := tmp.Write(contents); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpPath, path)
}
