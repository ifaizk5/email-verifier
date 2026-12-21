// Package history keeps finished checks in a folder on this computer.
package history

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/ifaizk5/email-verifier/internal/verify"
)

const (
	summarySuffix = ".summary.json"
	resultsSuffix = ".results.json"
	idLayout      = "20060102-150405.000"
)

// IDs become file names, so nothing else may reach the file system.
var idPattern = regexp.MustCompile(`^\d{8}-\d{6}\.\d{3}$`)

// Summary describes a session without its results, so a long history lists quickly.
type Summary struct {
	ID        string                `json:"id"`
	StartedAt time.Time             `json:"startedAt"`
	Mode      string                `json:"mode"`
	Expected  int                   `json:"expected"`
	Total     int                   `json:"total"`
	Counts    map[verify.Status]int `json:"counts"`
}

// Session is one check of a list. Total is below Expected when it was stopped early.
type Session struct {
	Summary Summary         `json:"summary"`
	Results []verify.Result `json:"results"`
}

// NewSession starts an empty session.
func NewSession(mode string, expected int) *Session {
	now := time.Now()
	return &Session{
		Summary: Summary{ID: now.UTC().Format(idLayout), StartedAt: now, Mode: mode, Expected: expected, Counts: map[verify.Status]int{}},
		Results: []verify.Result{},
	}
}

// Put adds a result, or replaces the earlier one for the same address.
func (s *Session) Put(results ...verify.Result) {
	position := make(map[string]int, len(s.Results))
	for i, result := range s.Results {
		position[result.Email] = i
	}
	for _, result := range results {
		if i, isKnown := position[result.Email]; isKnown {
			s.Results[i] = result
			continue
		}
		position[result.Email] = len(s.Results)
		s.Results = append(s.Results, result)
	}
	s.recount()
}

func (s *Session) recount() {
	s.Summary.Total = len(s.Results)
	s.Summary.Counts = map[verify.Status]int{}
	for _, result := range s.Results {
		s.Summary.Counts[result.Status]++
	}
}

// Select returns the results for the given addresses, in the given order.
func (s *Session) Select(emails []string) []verify.Result {
	byEmail := make(map[string]verify.Result, len(s.Results))
	for _, result := range s.Results {
		byEmail[result.Email] = result
	}
	selected := make([]verify.Result, 0, len(emails))
	for _, email := range emails {
		if result, isKnown := byEmail[email]; isKnown {
			selected = append(selected, result)
		}
	}
	return selected
}

// Store reads and writes sessions in one folder.
type Store struct {
	folder string
}

// NewStore creates the folder if needed.
func NewStore(folder string) (*Store, error) {
	return &Store{folder: folder}, os.MkdirAll(folder, 0o700)
}

// Save writes the results before the summary, so a listed session is always complete.
func (s *Store) Save(session *Session) error {
	if err := s.write(session.Summary.ID, resultsSuffix, session.Results); err != nil {
		return err
	}
	return s.write(session.Summary.ID, summarySuffix, session.Summary)
}

// List returns every readable session, newest first. Damaged files are reported in
// the error but do not hide the rest.
func (s *Store) List() ([]Summary, error) {
	summaries := []Summary{}
	entries, err := os.ReadDir(s.folder)
	if err != nil {
		return summaries, err
	}
	var problems []error
	for _, entry := range entries {
		id, isSummary := strings.CutSuffix(entry.Name(), summarySuffix)
		if !isSummary {
			continue
		}
		var summary Summary
		if err := s.read(id, summarySuffix, &summary); err != nil {
			problems = append(problems, err)
			continue
		}
		summaries = append(summaries, summary)
	}
	slices.SortFunc(summaries, func(a, b Summary) int { return strings.Compare(b.ID, a.ID) })
	return summaries, errors.Join(problems...)
}

// Load returns a full session.
func (s *Store) Load(id string) (*Session, error) {
	session := &Session{}
	if err := s.read(id, summarySuffix, &session.Summary); err != nil {
		return nil, err
	}
	if err := s.read(id, resultsSuffix, &session.Results); err != nil {
		return nil, err
	}
	return session, nil
}

// Delete removes a session. Deleting one that is already gone is not an error.
func (s *Store) Delete(id string) error {
	var problems []error
	for _, suffix := range []string{summarySuffix, resultsSuffix} {
		path, err := s.path(id, suffix)
		if err != nil {
			return err
		}
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			problems = append(problems, err)
		}
	}
	return errors.Join(problems...)
}

func (s *Store) path(id, suffix string) (string, error) {
	if !idPattern.MatchString(id) {
		return "", fmt.Errorf("invalid session id %q", id)
	}
	return filepath.Join(s.folder, id+suffix), nil
}

func (s *Store) read(id, suffix string, target any) error {
	path, err := s.path(id, suffix)
	if err != nil {
		return err
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(content, target)
}

func (s *Store) write(id, suffix string, value any) error {
	path, err := s.path(id, suffix)
	if err != nil {
		return err
	}
	return WriteJSON(path, value)
}

// WriteJSON replaces a file in one step, so a crash cannot leave it half written.
func WriteJSON(path string, value any) error {
	content, err := json.Marshal(value)
	if err != nil {
		return err
	}
	temporary := path + ".tmp"
	if err := os.WriteFile(temporary, content, 0o600); err != nil {
		return err
	}
	return os.Rename(temporary, path)
}

// Has reports whether a session is saved.
func (s *Store) Has(id string) bool {
	path, err := s.path(id, summarySuffix)
	if err != nil {
		return false
	}
	_, err = os.Stat(path)
	return err == nil
}
