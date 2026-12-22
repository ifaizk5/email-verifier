package verify

import (
	"encoding/csv"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Table is a list that came with other columns, such as names. Every row has as many cells
// as Header.
type Table struct {
	Header []string
	Rows   []Row
}

// Row is one row of the user's list, with the Key of each address in it.
type Row struct {
	Cells []string
	Keys  []string
}

// Key is the same for addresses that differ only in capital letters.
func Key(email string) string { return strings.ToLower(email) }

var (
	// ErrPlainList means the text has no columns besides the addresses.
	ErrPlainList = errors.New("the list has no other columns")
	// ErrUnclearTable means results could end up next to the wrong row.
	ErrUnclearTable = errors.New("the rows of this list cannot be matched to its addresses")
)

// ReadTable reads the user's text as a table. Its rows must hold exactly the addresses that
// ReadUnique finds.
func ReadTable(text string) (Table, error) {
	text = strings.TrimPrefix(text, byteOrderMark)
	reader := csv.NewReader(strings.NewReader(text))
	reader.Comma = separatorOf(text)
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true
	records, err := reader.ReadAll()
	if err != nil {
		return Table{}, ErrUnclearTable
	}
	table, err := newTable(records)
	if err != nil {
		return Table{}, err
	}
	if !table.matches(text) {
		return Table{}, ErrUnclearTable
	}
	return table, nil
}

// separatorOf picks the separator used most in the first line.
func separatorOf(text string) rune {
	line, _, _ := strings.Cut(strings.TrimSpace(text), "\n")
	return slices.MaxFunc([]rune{',', ';', '\t'}, func(a, b rune) int {
		return strings.Count(line, string(a)) - strings.Count(line, string(b))
	})
}

func newTable(records [][]string) (Table, error) {
	var table Table
	hasOtherColumns, isUnclear := false, false
	width := 0
	for i, cells := range records {
		keys, hasOther := readRow(cells)
		width = max(width, len(cells))
		isUnclear = isUnclear || slices.ContainsFunc(cells, hasMergedRows)
		hasOtherColumns = hasOtherColumns || hasOther && len(keys) > 0
		switch {
		case len(keys) > 0 || i > 0 && !table.isHeader(cells):
			table.Rows = append(table.Rows, Row{Cells: cells, Keys: keys})
		case i == 0:
			table.Header = cells
			hasOtherColumns = len(cells) > 1
		case !slices.Equal(table.Header, cells):
			isUnclear = true // Two files with different columns were joined.
		}
	}
	if !hasOtherColumns {
		return Table{}, ErrPlainList
	}
	if isUnclear {
		return Table{}, ErrUnclearTable
	}
	table.pad(width)
	return table, nil
}

// hasMergedRows spots a stray quote, which turns the rows after it into one long cell.
func hasMergedRows(cell string) bool {
	return strings.Contains(cell, "\n") && strings.Contains(cell, "@")
}

// isHeader finds the header of another file that was added below the first. A contact without
// an address can also hold a word such as "Email", but its email column is empty.
func (t *Table) isHeader(cells []string) bool {
	column := slices.IndexFunc(t.Header, isHeaderName)
	if column >= 0 && (column >= len(cells) || strings.TrimSpace(cells[column]) == "") {
		return false
	}
	return slices.ContainsFunc(cells, isHeaderName)
}

func isHeaderName(cell string) bool { return headerNames[strings.ToLower(strings.TrimSpace(cell))] }

// pad gives every row the same width, so that added columns line up.
func (t *Table) pad(width int) {
	if t.Header == nil {
		for i := range width {
			t.Header = append(t.Header, fmt.Sprintf("column_%d", i+1))
		}
	}
	t.Header = padded(t.Header, width)
	for i := range t.Rows {
		t.Rows[i].Cells = padded(t.Rows[i].Cells, width)
	}
}

func padded(cells []string, width int) []string {
	return append(slices.Clone(cells), make([]string, width-len(cells))...)
}

// readRow returns the keys of the addresses in a row, and whether it holds anything else.
func readRow(cells []string) (keys []string, hasOther bool) {
	for _, cell := range cells {
		found := addressesInField(cell, len(cells) > 1)
		if len(found) == 0 && strings.TrimSpace(cell) != "" {
			hasOther = true
		}
		for _, address := range found {
			address, _ = normalize(address)
			if key := Key(address); !slices.Contains(keys, key) {
				keys = append(keys, key)
			}
		}
	}
	return keys, hasOther
}

// addressesInField reads a cell the way ReadAddresses reads the same text in a line.
func addressesInField(cell string, isTableRow bool) []string {
	var addresses []string
	for line := range strings.Lines(cell) {
		if !isTableRow || strings.Contains(line, "@") {
			addresses = append(addresses, addressesIn(line)...)
		}
	}
	return addresses
}

func (t *Table) matches(text string) bool {
	entries, err := ReadUnique(strings.NewReader(text))
	if err != nil {
		return false
	}
	missing := make(map[string]bool, len(entries.Addresses))
	for _, address := range entries.Addresses {
		missing[Key(address)] = true
	}
	seen := map[string]bool{}
	for _, row := range t.Rows {
		for _, key := range row.Keys {
			if !missing[key] && !seen[key] {
				return false
			}
			seen[key] = true
			delete(missing, key)
		}
	}
	return len(missing) == 0
}
