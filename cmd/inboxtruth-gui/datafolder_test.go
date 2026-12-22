package main

import (
	"os"
	"path/filepath"
	"testing"
)

func writeSettings(t *testing.T, folder, content string) string {
	t.Helper()
	path := filepath.Join(folder, "settings.json")
	if err := os.MkdirAll(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func checkSettings(t *testing.T, folder, want string) {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(folder, "settings.json"))
	if err != nil || string(content) != want {
		t.Errorf("got %q, %v; want %q", content, err, want)
	}
}

func TestDataFolderMovesOldFiles(t *testing.T) {
	config := t.TempDir()
	current, old := filepath.Join(config, folderName), filepath.Join(config, oldFolderName)
	if got := dataFolder(config); got != current {
		t.Errorf("a new user got %q", got)
	}
	writeSettings(t, old, "old")
	if got := dataFolder(config); got != current || exists(old) {
		t.Errorf("got %q, old folder still there: %v", got, exists(old))
	}
	checkSettings(t, current, "old")
}

func TestDataFolderNeverReplacesNewFiles(t *testing.T) {
	config := t.TempDir()
	current, old := filepath.Join(config, folderName), filepath.Join(config, oldFolderName)
	writeSettings(t, current, "new")
	writeSettings(t, old, "old")
	if got := dataFolder(config); got != current {
		t.Errorf("got %q", got)
	}
	checkSettings(t, current, "new")
	checkSettings(t, old, "old")
}
