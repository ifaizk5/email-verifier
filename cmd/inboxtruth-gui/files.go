package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

var (
	listExtensions = []string{".csv", ".txt"}
	errNotAList    = errors.New("only CSV and TXT files can be opened. From Excel, use Save As and choose CSV")
)

// ChooseFiles lets the user pick lists and returns the text of each one. It returns none if
// the user closes the dialog. The page must not use <input type="file"> for this: its dialog
// takes the focus in a way that makes the window library end the whole app.
func (a *App) ChooseFiles() ([]string, error) {
	paths, err := runtime.OpenMultipleFilesDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "Choose lists",
		Filters: []runtime.FileFilter{{DisplayName: "CSV and TXT files", Pattern: "*.csv;*.txt"}},
	})
	if err != nil {
		return nil, err
	}
	return readLists(paths)
}

func readLists(paths []string) ([]string, error) {
	texts := make([]string, 0, len(paths))
	for _, path := range paths {
		if !slices.Contains(listExtensions, strings.ToLower(filepath.Ext(path))) {
			return nil, errNotAList
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("%s could not be read: %w", filepath.Base(path), err)
		}
		texts = append(texts, string(content))
	}
	return texts, nil
}
