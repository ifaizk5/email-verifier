package report

import (
	"encoding/csv"
	"io"
	"regexp"

	"github.com/ifaizk5/inboxtruth/internal/verify"
)

const (
	// Without this mark, Excel shows accented letters in a CSV file wrongly.
	byteOrderMark = "\uFEFF"
	// The user's file may already have columns such as "email" and "status".
	columnPrefix = "result_"
)

var phoneNumber = regexp.MustCompile(`^[+-]?[\d\s().-]+$`)

// SaveTable writes the user's own rows as CSV, with the results in extra columns. A row with
// several addresses is repeated for each one. With isWhole, rows without a result are kept too.
func SaveTable(path string, table verify.Table, results []verify.Result, isWhole bool) error {
	return create(path, func(output io.Writer) error {
		if _, err := io.WriteString(output, byteOrderMark); err != nil {
			return err
		}
		rows := csv.NewWriter(output)
		if err := rows.WriteAll(tableRows(table, results, isWhole)); err != nil {
			return err
		}
		return rows.Error()
	})
}

func tableRows(table verify.Table, results []verify.Result, isWhole bool) [][]string {
	header := escapeOriginal(table.Header)
	for _, name := range resultColumns {
		header = append(header, columnPrefix+name)
	}
	byKey := make(map[string]verify.Result, len(results))
	for _, result := range results {
		byKey[verify.Key(result.Email)] = result
	}
	rows := [][]string{header}
	for _, row := range table.Rows {
		original, isWritten := escapeOriginal(row.Cells), false
		for _, key := range row.Keys {
			if result, isKnown := byKey[key]; isKnown {
				rows = append(rows, join(original, escapeAll(resultCells(result))))
				isWritten = true
			}
		}
		if isWhole && !isWritten {
			rows = append(rows, join(original, make([]string, len(resultColumns))))
		}
	}
	return rows
}

func join(original, added []string) []string {
	return append(append(make([]string, 0, len(original)+len(added)), original...), added...)
}

// escapeOriginal leaves phone numbers such as "+1 555 0100" as they were.
func escapeOriginal(cells []string) []string {
	escaped := escapeAll(cells)
	for i, cell := range cells {
		if phoneNumber.MatchString(cell) {
			escaped[i] = cell
		}
	}
	return escaped
}
