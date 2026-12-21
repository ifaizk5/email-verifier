package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/ifaizk5/email-verifier/internal/history"
	"github.com/ifaizk5/email-verifier/internal/report"
)

// Sessions lists saved sessions, newest first.
func (a *App) Sessions() []history.Summary {
	summaries, err := a.store.List()
	if err != nil {
		runtime.LogWarningf(a.ctx, "some history could not be read: %v", err)
	}
	return summaries
}

// OpenSession returns a session with its results.
func (a *App) OpenSession(id string) (history.Session, error) {
	session, err := a.session(id)
	if err != nil {
		return history.Session{}, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	copied := *session
	copied.Results = slices.Clone(session.Results)
	return copied, nil
}

// DeleteSession removes a session from this computer.
func (a *App) DeleteSession(id string) error {
	if err := a.store.Delete(id); err != nil {
		return fmt.Errorf("this session could not be deleted: %w", err)
	}
	return nil
}

// Export saves the given addresses of a session, in the given order. It returns an
// empty path if the user closes the dialog.
func (a *App) Export(sessionID string, emails []string, format string) (string, error) {
	if !slices.Contains(exportFormats, format) {
		return "", errors.New("unknown export format")
	}
	session, err := a.OpenSession(sessionID)
	if err != nil {
		return "", err
	}
	name := strings.ToUpper(format)
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Export results",
		DefaultFilename: "email-results." + format,
		Filters:         []runtime.FileFilter{{DisplayName: name + " files", Pattern: "*." + format}},
	})
	if err != nil || path == "" {
		return "", err
	}
	if err := report.Save(path, format, session.Select(emails)); err != nil {
		return "", fmt.Errorf("the file could not be saved: %w", err)
	}
	return path, nil
}

// session prefers the copy in memory, which may be newer than the saved one.
func (a *App) session(id string) (*history.Session, error) {
	a.mu.Lock()
	current := a.current
	a.mu.Unlock()
	if current != nil && current.Summary.ID == id {
		return current, nil
	}
	session, err := a.store.Load(id)
	if err != nil {
		return nil, fmt.Errorf("this session could not be opened: %w", err)
	}
	return session, nil
}
