package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/ifaizk5/inboxtruth/internal/history"
	"github.com/ifaizk5/inboxtruth/internal/report"
	"github.com/ifaizk5/inboxtruth/internal/verify"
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

// DeleteSessions removes sessions from this computer. A problem with one does not keep the
// others from being deleted.
func (a *App) DeleteSessions(ids []string) error {
	var problems []error
	for _, id := range ids {
		problems = append(problems, a.store.Delete(id))
	}
	return errors.Join(problems...)
}

// Exported tells the window what was saved. Path is empty if the user closed the dialog.
type Exported struct {
	Path string `json:"path"`
	// HasLostColumns says that the list had other columns, but they could not be kept.
	HasLostColumns bool `json:"hasLostColumns"`
}

// Export saves the given addresses of a session, in the given order. A CSV of a list that had
// other columns keeps them, in the order of that list.
func (a *App) Export(sessionID string, emails []string, format string) (Exported, error) {
	if !slices.Contains(exportFormats, format) {
		return Exported{}, errors.New("unknown export format")
	}
	session, err := a.OpenSession(sessionID)
	if err != nil {
		return Exported{}, err
	}
	name := strings.ToUpper(format)
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Export results",
		DefaultFilename: "email-results." + format,
		Filters:         []runtime.FileFilter{{DisplayName: name + " files", Pattern: "*." + format}},
	})
	if err != nil || path == "" {
		return Exported{}, err
	}
	hasLostColumns, err := saveResults(path, format, session, emails)
	if err != nil {
		return Exported{}, fmt.Errorf("the file could not be saved: %w", err)
	}
	return Exported{path, hasLostColumns}, nil
}

func saveResults(path, format string, session history.Session, emails []string) (hasLostColumns bool, err error) {
	results := session.Select(emails)
	if format != "csv" {
		return false, report.Save(path, format, results)
	}
	table, err := verify.ReadTable(session.Source)
	if err != nil {
		return errors.Is(err, verify.ErrUnclearTable), report.Save(path, format, results)
	}
	return false, report.SaveTable(path, table, results, len(results) == len(session.Results))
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
