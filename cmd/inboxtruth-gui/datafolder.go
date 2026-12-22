package main

import (
	"os"
	"path/filepath"
)

const (
	folderName = "InboxTruth"
	// The app was called Email Verifier up to v0.6.1.
	oldFolderName = "EmailVerifier"
)

// dataFolder returns where the app keeps its files, moving them from the old name first.
// Windows refuses the move while an older copy of the app is open. The old folder is then
// used for now, so nothing seems lost, and the next start tries again.
func dataFolder(configFolder string) string {
	folder, old := filepath.Join(configFolder, folderName), filepath.Join(configFolder, oldFolderName)
	if exists(folder) || !exists(old) {
		return folder
	}
	if err := os.Rename(old, folder); err != nil {
		return old
	}
	return folder
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
