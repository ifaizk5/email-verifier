package verify

import (
	"encoding/csv"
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

// ReadTable reads the user's text as a table. It reports false when the text has no other
// columns, or when its rows do not hold exactly the addresses that ReadUnique finds, because
// results could then end up next to the wrong row.
func ReadTable(text string) (Table, bool) {
	text = strings.TrimPrefix(text, byteOrderMark)
	reader := csv.NewReader(strings.NewReader(text))
	reader.Comma = separatorOf(text)
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true
	records, err := reader.ReadAll()
	if err != nil || len(records) == 0 {
		return Table{}, false
	}
	table, isTable := newTable(records)
	return table, isTable && table.matches(text)
}

// separatorOf picks the separator used most in the first line.
func separatorOf(text string) rune {
	line, _, _ := strings.Cut(strings.TrimSpace(text), "\n")
	return slices.MaxFunc([]rune{',', ';', '\t'}, func(a, b rune) int {
		return strings.Count(line, string(a)) - strings.Count(line, string(b))
	})
}

func newTable(records [][]string) (Table, bool) {
	var table Table
	hasOtherColumns := false
	width := 0
	for i, cells := range records {
		keys, hasOther := readRow(cells)
		width = max(width, len(cells))
		hasOtherColumns = hasOtherColumns || hasOther && len(keys) > 0
		switch {
		case !isHeader(cells, keys, i):
			table.Rows = append(table.Rows, Row{Cells: cells, Keys: keys})
		case table.Header == nil:
			table.Header = cells
		case !slices.Equal(table.Header, cells):
			return Table{}, false // Two files with different columns were joined.
		}
	}
	table.pad(width)
	return table, hasOtherColumns
}

// isHeader accepts any first row without an address, and later rows that name an email column.
func isHeader(cells, keys []string, position int) bool {
	if len(keys) > 0 {
		return false
	}
	return position == 0 || slices.ContainsFunc(cells, func(cell string) bool {
		return headerNames[strings.ToLower(strings.TrimSpace(cell))]
	})
}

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
