package verify

import (
	"bufio"
	"io"
	"strings"
)

const byteOrderMark = string(rune(0xFEFF))

var headerNames = setOf("email", "e-mail", "emails", "email address", "address")

// ReadAddresses finds addresses in a plain list, a CSV file or text copied from an
// email program, such as "Ann <ann@example.com>; bob@example.com".
//
// A line without any "@" is kept, so a mistyped address is reported instead of
// vanishing. Header rows, and table rows with no address, are skipped.
func ReadAddresses(input io.Reader) ([]string, error) {
	var addresses []string
	scanner := bufio.NewScanner(input)
	for scanner.Scan() {
		// Windows editors may start a file with an invisible byte order mark.
		addresses = append(addresses, addressesIn(strings.TrimPrefix(scanner.Text(), byteOrderMark))...)
	}
	return addresses, scanner.Err()
}

func addressesIn(line string) []string {
	cells := strings.FieldsFunc(line, isSeparator)
	var addresses []string
	for _, cell := range cells {
		if strings.Contains(cell, "@") {
			addresses = append(addresses, cleanCell(cell))
		}
	}
	isTableRow := strings.IndexFunc(line, isSeparator) >= 0
	if len(addresses) > 0 || isTableRow || len(cells) == 0 {
		return addresses
	}
	only := cleanCell(cells[0])
	if only == "" || headerNames[strings.ToLower(only)] {
		return nil
	}
	return []string{only}
}

func isSeparator(r rune) bool { return r == ',' || r == ';' || r == '\t' }

// cleanCell removes CSV quotes and any display name around <address>.
func cleanCell(cell string) string {
	cell = strings.TrimSpace(cell)
	if len(cell) > 1 && cell[0] == '"' && cell[len(cell)-1] == '"' {
		cell = strings.TrimSpace(cell[1 : len(cell)-1])
	}
	open := strings.LastIndexByte(cell, '<')
	if open >= 0 && strings.HasSuffix(cell, ">") {
		return strings.TrimSpace(cell[open+1 : len(cell)-1])
	}
	return cell
}
