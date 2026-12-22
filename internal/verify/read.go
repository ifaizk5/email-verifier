package verify

import (
	"bufio"
	"errors"
	"io"
	"strings"
)

const (
	byteOrderMark = string(rune(0xFEFF))
	// A long comma-separated list can arrive as one line.
	maxLineBytes = 64 << 20
)

var headerNames = setOf("email", "e-mail", "emails", "email address", "address")

// Entries is what was found in the user's input. Addresses holds each address once,
// including unreadable ones, so that every entry gets a result.
type Entries struct {
	Addresses  []string `json:"addresses"`
	Duplicates int      `json:"duplicates"`
	Unreadable []string `json:"unreadable"`
}

// ReadUnique finds addresses like ReadAddresses, then sets repeats aside. Capital
// letters are ignored when comparing, as they are by mail providers in practice.
func ReadUnique(input io.Reader) (Entries, error) {
	found, err := ReadAddresses(input)
	entries := Entries{Addresses: []string{}, Unreadable: []string{}}
	seen := map[string]bool{}
	for _, text := range found {
		text, parseErr := normalize(text)
		key := Key(text)
		if seen[key] {
			entries.Duplicates++
			continue
		}
		seen[key] = true
		entries.Addresses = append(entries.Addresses, text)
		if errors.Is(parseErr, errBadSyntax) {
			entries.Unreadable = append(entries.Unreadable, text)
		}
	}
	return entries, err
}

// normalize returns the form that results use. Text that is not an address stays as it is.
func normalize(text string) (string, error) {
	address, err := ParseAddress(text)
	if err != nil {
		return text, err
	}
	return address.String(), nil
}

// ReadAddresses finds addresses in a plain list, a CSV file or text copied from an
// email program, such as "Ann <ann@example.com>; bob@example.com".
//
// A line without any "@" is kept, so a mistyped address is reported instead of
// vanishing. Header rows, and table rows with no address, are skipped.
func ReadAddresses(input io.Reader) ([]string, error) {
	var addresses []string
	scanner := bufio.NewScanner(input)
	scanner.Buffer(nil, maxLineBytes)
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
			addresses = append(addresses, addressesInCell(cell)...)
		}
	}
	isTableRow := strings.IndexFunc(line, isSeparator) >= 0
	if len(addresses) > 0 || isTableRow || len(cells) == 0 {
		return addresses
	}
	only := unquote(cells[0])
	if only == "" || headerNames[strings.ToLower(only)] {
		return nil
	}
	return []string{only}
}

func isSeparator(r rune) bool { return r == ',' || r == ';' || r == '\t' }

// addressesInCell handles "Ann <ann@example.com>", "Ann ann@example.com" and
// several addresses separated by spaces.
func addressesInCell(cell string) []string {
	cell = unquote(cell)
	open := strings.LastIndexByte(cell, '<')
	if open >= 0 && strings.HasSuffix(cell, ">") {
		return []string{strings.TrimSpace(cell[open+1 : len(cell)-1])}
	}
	if _, err := ParseAddress(cell); !errors.Is(err, errBadSyntax) {
		return []string{cell}
	}
	var addresses []string
	for _, word := range strings.Fields(cell) {
		if at := strings.IndexByte(word, '@'); at > 0 && at < len(word)-1 {
			addresses = append(addresses, word)
		}
	}
	if len(addresses) == 0 {
		return []string{cell}
	}
	return addresses
}

func unquote(cell string) string {
	cell = strings.TrimSpace(cell)
	if len(cell) > 1 && cell[0] == '"' && cell[len(cell)-1] == '"' {
		return strings.TrimSpace(cell[1 : len(cell)-1])
	}
	// A quoted cell that holds a comma, such as "a@example.com, b@example.com", arrives in pieces.
	if strings.Count(cell, `"`) == 1 {
		return strings.TrimSpace(strings.Trim(cell, `"`))
	}
	return cell
}
