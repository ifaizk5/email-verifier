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
	"sync"
	"time"

	"github.com/ifaizk5/inboxtruth/internal/verify"
)

const (
	summarySuffix = ".summary.json"
	resultsSuffix = ".results.json"
	sourceSuffix  = ".source.json"
	idLayout      = "20060102-150405.000"
)

// IDs become file names, so nothing else may reach the file system.
var idPattern = regexp.MustCompile(`^\d{8}-\d{6}\.\d{3}$`)

// Summary describes a session without its results, so a long history lists quickly.
type Summary struct {
	ID        string    `json:"id"`
	StartedAt time.Time `json:"startedAt"`
	Mode      string    `json:"mode"`
	Expected  int       `json:"expected"`
	// HasSource says that the original list was kept, so an unfinished check can continue.
	HasSource bool                  `json:"hasSource"`
	Total     int                   `json:"total"`
	Counts    map[verify.Status]int `json:"counts"`
}

// Session is one check of a list. Total is below Expected when it was stopped early.
// Source is the text the user gave, with any other columns it had.
type Session struct {
	Summary Summary         `json:"summary"`
	Results []verify.Result `json:"results"`
	Source  string          `json:"-"`
}

// NewSession starts an empty session.
func NewSession(mode, source string, expected int) *Session {
	now := time.Now()
	return &Session{
		Summary: Summary{ID: now.UTC().Format(idLayout), StartedAt: now, Mode: mode, Expected: expected, HasSource: true, Counts: map[verify.Status]int{}},
		Results: []verify.Result{},
		Source:  source,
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

// Store reads and writes sessions in one folder. It is safe for concurrent use: Windows refuses
// to replace a file that is being read, so reading and writing must take turns.
type Store struct {
	folder string
	mu     sync.Mutex
}

// NewStore creates the folder if needed.
func NewStore(folder string) (*Store, error) {
	return &Store{folder: folder}, os.MkdirAll(folder, 0o700)
}

// Save writes the summary after the files it needs, so a listed session can always be opened.
// The progress file goes last, because everything in it is saved by then.
func (s *Store) Save(session *Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := session.Summary.ID
	if session.Summary.HasSource && !s.has(id, sourceSuffix) {
		if err := s.write(id, sourceSuffix, session.Source); err != nil {
			return err
		}
	}
	if err := s.write(id, resultsSuffix, session.Results); err != nil {
		return err
	}
	if err := s.write(id, summarySuffix, session.Summary); err != nil {
		return err
	}
	return s.remove(id, progressSuffix)
}

// List returns every readable session, newest first. Damaged files are reported in
// the error but do not hide the rest.
func (s *Store) List() ([]Summary, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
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
		summary, err := s.summary(id)
		if err != nil {
			problems = append(problems, err)
			continue
		}
		summaries = append(summaries, summary)
	}
	slices.SortFunc(summaries, func(a, b Summary) int { return strings.Compare(b.ID, a.ID) })
	return summaries, errors.Join(problems...)
}

// summary counts the results again if the app closed before it could save them.
func (s *Store) summary(id string) (Summary, error) {
	if s.has(id, progressSuffix) {
		session, err := s.load(id)
		if err != nil {
			return Summary{}, err
		}
		return session.Summary, nil
	}
	var summary Summary
	return summary, s.read(id, summarySuffix, &summary)
}

// Load returns a full session, including results from a check that was cut off.
func (s *Store) Load(id string) (*Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.load(id)
}

func (s *Store) load(id string) (*Session, error) {
	session := &Session{}
	if err := s.read(id, summarySuffix, &session.Summary); err != nil {
		return nil, err
	}
	if err := s.read(id, resultsSuffix, &session.Results); err != nil {
		return nil, err
	}
	if session.Summary.HasSource {
		if err := s.read(id, sourceSuffix, &session.Source); err != nil {
			return nil, err
		}
	}
	unsaved, err := s.progress(id)
	if err != nil {
		return nil, err
	}
	if len(unsaved) > 0 {
		session.Put(unsaved...)
	}
	return session, nil
}

// Delete removes a session. Deleting one that is already gone is not an error.
func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var problems []error
	for _, suffix := range []string{summarySuffix, progressSuffix, resultsSuffix, sourceSuffix} {
		problems = append(problems, s.remove(id, suffix))
	}
	return errors.Join(problems...)
}

func (s *Store) remove(id, suffix string) error {
	path, err := s.path(id, suffix)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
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

// WriteJSON replaces a file in one step, so a crash or power cut cannot leave it half written.
func WriteJSON(path string, value any) error {
	content, err := json.Marshal(value)
	if err != nil {
		return err
	}
	temporary := path + ".tmp"
	file, err := os.OpenFile(temporary, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if err := writeSynced(file, content); err != nil {
		return err
	}
	return os.Rename(temporary, path)
}

// writeSynced returns once the content is on the disk, and closes the file.
func writeSynced(file *os.File, content []byte) error {
	_, err := file.Write(content)
	return errors.Join(err, file.Sync(), file.Close())
}

// Has reports whether a session is saved.
func (s *Store) Has(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.has(id, summarySuffix)
}

func (s *Store) has(id, suffix string) bool {
	path, err := s.path(id, suffix)
	if err != nil {
		return false
	}
	_, err = os.Stat(path)
	return err == nil
}
