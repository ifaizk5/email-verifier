// Package report writes results as text, JSON lines or CSV.
package report

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/ifaizk5/inboxtruth/internal/verify"
)

// Writer writes one result.
type Writer func(verify.Result) error

var formats = map[string]func(io.Writer) (Writer, error){
	"text": newText,
	"json": newJSON,
	"csv":  NewCSV,
}

// New returns a Writer for the "text", "json" or "csv" format.
func New(format string, output io.Writer) (Writer, error) {
	create, isKnown := formats[format]
	if !isKnown {
		return nil, fmt.Errorf("unknown format %q: use text, json or csv", format)
	}
	return create(output)
}

// newText quotes addresses, because untrusted input could contain terminal codes.
func newText(output io.Writer) (Writer, error) {
	return func(result verify.Result) error {
		line := fmt.Sprintf("%-8s %-36s %q", result.Status, verify.Reasons[result.Reason].Title, result.Email)
		if result.Suggestion != "" {
			line += fmt.Sprintf("  did you mean %q?", result.Suggestion)
		}
		_, err := fmt.Fprintln(output, line)
		return err
	}, nil
}

func newJSON(output io.Writer) (Writer, error) {
	encoder := json.NewEncoder(output)
	return func(result verify.Result) error { return encoder.Encode(result) }, nil
}

// NewCSV writes the header row and returns a Writer for the rows below it.
func NewCSV(output io.Writer) (Writer, error) {
	table := csv.NewWriter(output)
	writeRow := func(cells ...string) error {
		if err := table.Write(escapeAll(cells)); err != nil {
			return err
		}
		table.Flush()
		return table.Error()
	}
	write := func(result verify.Result) error { return writeRow(resultCells(result)...) }
	return write, writeRow(resultColumns...)
}

var resultColumns = []string{"email", "status", "reason", "role", "disposable",
	"suggestion", "retryable", "smtp_reply", "checked_at", "explanation", "provider"}

func resultCells(r verify.Result) []string {
	return []string{r.Email, string(r.Status), r.Reason,
		strconv.FormatBool(r.Flags.Role), strconv.FormatBool(r.Flags.Disposable),
		r.Suggestion, strconv.FormatBool(r.Retryable), r.Reply, r.CheckedAt.Format(time.RFC3339),
		verify.Reasons[r.Reason].Detail, r.Provider}
}

func escapeAll(cells []string) []string {
	escaped := make([]string, len(cells))
	for i, cell := range cells {
		escaped[i] = escapeFormula(cell)
	}
	return escaped
}

// escapeFormula stops a spreadsheet from running a cell such as "=cmd()" as a formula.
func escapeFormula(cell string) string {
	if cell != "" && strings.ContainsRune("=+-@\t\r", rune(cell[0])) {
		return "'" + cell
	}
	return cell
}
