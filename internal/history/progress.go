package history

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"

	"github.com/ifaizk5/inboxtruth/internal/verify"
)

const progressSuffix = ".progress.jsonl"

// Append records new results of a saved session at once, so a crash or power cut loses only
// the addresses being checked at that moment. It does nothing for a session that is not saved.
func (s *Store) Append(id string, results []verify.Result) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.has(id, summarySuffix) {
		return nil
	}
	path, err := s.path(id, progressSuffix)
	if err != nil {
		return err
	}
	// Starting on a new line keeps a half-written line from spoiling the next result.
	lines := bytes.NewBufferString("\n")
	encoder := json.NewEncoder(lines)
	for _, result := range results {
		if err := encoder.Encode(result); err != nil {
			return err
		}
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	return writeSynced(file, lines.Bytes())
}

// progress returns the results that were recorded but not yet saved with the others.
func (s *Store) progress(id string) ([]verify.Result, error) {
	path, err := s.path(id, progressSuffix)
	if err != nil {
		return nil, err
	}
	content, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var results []verify.Result
	for line := range bytes.Lines(content) {
		var result verify.Result
		// A crash can cut the last line short. That address is simply checked again.
		if json.Unmarshal(line, &result) == nil && result.Email != "" {
			results = append(results, result)
		}
	}
	return results, nil
}

// Remaining returns the addresses of the original list that have no result yet.
func (s *Session) Remaining(addresses []string) []string {
	checked := make(map[string]bool, len(s.Results))
	for _, result := range s.Results {
		checked[result.Email] = true
	}
	var remaining []string
	for _, address := range addresses {
		if !checked[address] {
			remaining = append(remaining, address)
		}
	}
	return remaining
}
