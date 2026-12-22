package report

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ifaizk5/inboxtruth/internal/verify"
)

const contacts = "Name,Email,status,Phone\n" +
	"José,a@example.com,old,+92 300 1234567\n" +
	"Bob,b@example.com,=cmd(),\n" +
	"Empty,,,\n" +
	"José again,A@Example.com,,\n"

func saveContacts(t *testing.T, results []verify.Result, isWhole bool) [][]string {
	t.Helper()
	table, isTable := verify.ReadTable(contacts)
	if !isTable {
		t.Fatal("not read as a table")
	}
	path := filepath.Join(t.TempDir(), "out.csv")
	if err := SaveTable(path, table, results, isWhole); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text, hasMark := strings.CutPrefix(string(content), byteOrderMark)
	rows, err := csv.NewReader(strings.NewReader(text)).ReadAll()
	if err != nil || !hasMark {
		t.Fatalf("mark %v, %v", hasMark, err)
	}
	return rows
}

func TestSaveTableKeepsEveryRow(t *testing.T) {
	rows := saveContacts(t, []verify.Result{
		{Email: "b@example.com", Status: verify.Invalid},
		{Email: "a@example.com", Status: verify.Valid},
	}, true)
	var got []string
	for _, row := range rows {
		got = append(got, strings.Join(row[:6], "|"))
	}
	want := []string{
		"Name|Email|status|Phone|result_email|result_status",
		"José|a@example.com|old|+92 300 1234567|a@example.com|valid",
		"Bob|b@example.com|'=cmd()||b@example.com|invalid",
		"Empty|||||",
		"José again|A@Example.com|||a@example.com|valid",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got\n%s", strings.Join(got, "\n"))
	}
}

func TestSaveTableKeepsOnlyChosenRows(t *testing.T) {
	rows := saveContacts(t, []verify.Result{{Email: "b@example.com", Status: verify.Invalid}}, false)
	if len(rows) != 2 || rows[1][0] != "Bob" {
		t.Errorf("got %q", rows)
	}
}
