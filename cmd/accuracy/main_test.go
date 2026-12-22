package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func save(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "table.csv")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

const labels = "email,exists\na@example.com,yes\nb@example.com,yes\nc@example.com,no\nd@example.com,no\n"

func TestReport(t *testing.T) {
	results := "email,status,reason\nA@example.com,valid,mailbox_accepted\nb@example.com,invalid,mailbox_not_found\n" +
		"c@example.com,valid,mailbox_accepted\nd@example.com,unknown,timeout\n"
	var output strings.Builder
	if err := run(save(t, labels), save(t, results), &output); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"50.0% (1 of 2), target at most 0.5%",
		"50.0% (1 of 2), target at least 97%",
		"25.0% (1 of 4), target at most 15%",
		"b@example.com: invalid (mailbox_not_found)",
		"c@example.com: valid (mailbox_accepted)",
	} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("report lacks %q:\n%s", want, output.String())
		}
	}
}

func TestBadTablesAreRefused(t *testing.T) {
	results := "email,status,reason\na@example.com,valid,mailbox_accepted\n"
	cases := map[string][2]string{
		"missing result": {labels, results},
		"unclear label":  {"email,exists\na@example.com,maybe\n", results},
		"missing column": {"email\na@example.com\n", results},
		"no rows":        {"email,exists\n", results},
	}
	for name, tables := range cases {
		t.Run(name, func(t *testing.T) {
			if err := run(save(t, tables[0]), save(t, tables[1]), &strings.Builder{}); err == nil {
				t.Error("expected an error")
			}
		})
	}
}
