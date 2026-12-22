// Package secret keeps a small secret in a file that only this Windows user can read.
package secret

import (
	"encoding/json"
	"errors"
	"os"
)

// Save encrypts the value and replaces the file.
func Save(path string, value any) error {
	content, err := json.Marshal(value)
	if err != nil {
		return err
	}
	sealed, err := seal(content)
	if err != nil {
		return err
	}
	return os.WriteFile(path, sealed, 0o600)
}

// Load reads the file into the target. It reports false when nothing is saved.
func Load(path string, target any) (bool, error) {
	sealed, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	content, err := open(sealed)
	if err != nil {
		return false, err
	}
	return true, json.Unmarshal(content, target)
}

// Remove deletes the file. Removing a missing file is not an error.
func Remove(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}
