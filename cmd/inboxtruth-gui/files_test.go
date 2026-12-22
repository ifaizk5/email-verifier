package main

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestReadLists(t *testing.T) {
	folder := t.TempDir()
	write := func(name, content string) string {
		path := filepath.Join(folder, name)
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	first, second, workbook := write("A.CSV", "a@example.com"), write("b.txt", "b@example.com"), write("c.xlsx", "PK")
	if texts, err := readLists([]string{first, second}); err != nil || !slices.Equal(texts, []string{"a@example.com", "b@example.com"}) {
		t.Errorf("got %q, %v", texts, err)
	}
	if _, err := readLists([]string{first, workbook}); !errors.Is(err, errNotAList) {
		t.Errorf("got %v", err)
	}
	if _, err := readLists([]string{filepath.Join(folder, "gone.csv")}); err == nil || !strings.Contains(err.Error(), "gone.csv") {
		t.Errorf("got %v", err)
	}
	if texts, err := readLists(nil); err != nil || len(texts) != 0 {
		t.Errorf("got %q, %v", texts, err)
	}
}

// Its dialog shuts the app down, so it must not come back.
func TestPageHasNoFileInput(t *testing.T) {
	err := filepath.WalkDir(filepath.Join("frontend", "src"), func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := os.ReadFile(path)
		if strings.Contains(string(content), `type="file"`) {
			t.Errorf("%s has a file input. Use ChooseFiles instead", path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestDecodeKeepsAccents(t *testing.T) {
	for name, content := range map[string]string{
		"utf-8":        "José",
		"utf-8 mark":   "\uFEFFJosé",
		"windows-1252": "Jos\xe9",
		"utf-16":       "\xff\xfeJ\x00o\x00s\x00\xe9\x00",
	} {
		if text, err := decode([]byte(content)); err != nil || text != "José" {
			t.Errorf("%s: got %q, %v", name, text, err)
		}
	}
}
