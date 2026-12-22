// Command accuracy compares saved results with addresses whose real state is known.
// It never contacts a mail server.
package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ifaizk5/email-verifier/internal/verify"
)

// Targets from the PRD, in percent.
const (
	maxGoodCalledInvalid = 0.5
	minValidReal         = 97
	maxUnknown           = 15
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "Usage: accuracy labels.csv results.csv\n"+
			"labels.csv needs the columns email and exists (yes or no); results.csv comes from email-verifier -format csv")
		os.Exit(2)
	}
	if err := run(os.Args[1], os.Args[2], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(labelsPath, resultsPath string, output io.Writer) error {
	labels, err := readTable(labelsPath, "email", "exists")
	if err != nil {
		return err
	}
	results, err := readTable(resultsPath, "email", "status", "reason")
	if err != nil {
		return err
	}
	found, err := compare(labels, results)
	if err != nil {
		return err
	}
	return found.write(output)
}

type row map[string]string

func readTable(path string, required ...string) ([]row, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	records, err := csv.NewReader(file).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if len(records) < 2 {
		return nil, fmt.Errorf("%s has no rows", path)
	}
	var rows []row
	for _, record := range records[1:] {
		cells := row{}
		for i, name := range records[0] {
			cells[name] = record[i]
		}
		rows = append(rows, cells)
	}
	for _, name := range required {
		if _, isPresent := rows[0][name]; !isPresent {
			return nil, fmt.Errorf("%s has no %q column", path, name)
		}
	}
	return rows, nil
}

// tally counts results by status.
type tally map[verify.Status]int

func (t tally) total() int {
	sum := 0
	for _, count := range t {
		sum += count
	}
	return sum
}

type comparison struct {
	real     tally
	missing  tally
	mistakes []string
}

func compare(labels, results []row) (comparison, error) {
	byEmail := map[string]row{}
	for _, result := range results {
		byEmail[strings.ToLower(result["email"])] = result
	}
	found := comparison{real: tally{}, missing: tally{}}
	for _, label := range labels {
		result, isChecked := byEmail[strings.ToLower(label["email"])]
		if !isChecked {
			return found, fmt.Errorf("no result for %s", label["email"])
		}
		if err := found.add(label, result); err != nil {
			return found, err
		}
	}
	return found, nil
}

func (c *comparison) add(label, result row) error {
	status := verify.Status(result["status"])
	var wrong verify.Status
	switch label["exists"] {
	case "yes":
		c.real[status]++
		wrong = verify.Invalid
	case "no":
		c.missing[status]++
		wrong = verify.Valid
	default:
		return errors.New(`the exists column must be yes or no, for ` + label["email"])
	}
	if status == wrong {
		c.mistakes = append(c.mistakes, fmt.Sprintf("%s: %s (%s)", result["email"], status, result["reason"]))
	}
	return nil
}

func (c comparison) write(output io.Writer) error {
	var text strings.Builder
	fmt.Fprintf(&text, "%-15s %6s %6s %8s %8s %6s\n", "", "valid", "risky", "invalid", "unknown", "total")
	writeTally(&text, "exists", c.real)
	writeTally(&text, "does not exist", c.missing)

	valid := c.real[verify.Valid] + c.missing[verify.Valid]
	unknown := c.real[verify.Unknown] + c.missing[verify.Unknown]
	fmt.Fprintln(&text)
	writeMeasure(&text, measure{"good addresses called invalid", c.real[verify.Invalid], c.real.total(), "at most", maxGoodCalledInvalid})
	writeMeasure(&text, measure{"valid results that really exist", c.real[verify.Valid], valid, "at least", minValidReal})
	writeMeasure(&text, measure{"unknown results", unknown, c.real.total() + c.missing.total(), "at most", maxUnknown})

	fmt.Fprintf(&text, "\nresults that disagree with the labels: %d\n", len(c.mistakes))
	for _, mistake := range c.mistakes {
		fmt.Fprintln(&text, "  "+mistake)
	}
	_, err := io.WriteString(output, text.String())
	return err
}

func writeTally(text io.Writer, name string, t tally) {
	fmt.Fprintf(text, "%-15s %6d %6d %8d %8d %6d\n", name,
		t[verify.Valid], t[verify.Risky], t[verify.Invalid], t[verify.Unknown], t.total())
}

type measure struct {
	name        string
	part, whole int
	bound       string
	target      float64
}

func writeMeasure(text io.Writer, m measure) {
	share := "no data"
	if m.whole > 0 {
		share = fmt.Sprintf("%.1f%%", 100*float64(m.part)/float64(m.whole))
	}
	fmt.Fprintf(text, "%-32s %7s (%d of %d), target %s %g%%\n", m.name, share, m.part, m.whole, m.bound, m.target)
}
