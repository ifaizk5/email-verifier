package report

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/ifaizk5/inboxtruth/internal/verify"
)

var fileWriters = map[string]func(io.Writer, []verify.Result) error{
	"csv":  writeCSV,
	"json": writeJSON,
	"txt":  writeAddresses,
}

// Save writes results to a file as "csv", "json" or "txt". A txt file holds only the addresses.
func Save(path, format string, results []verify.Result) error {
	write, isKnown := fileWriters[format]
	if !isKnown {
		return fmt.Errorf("unknown file format %q", format)
	}
	return create(path, func(output io.Writer) error { return write(output, results) })
}

func create(path string, write func(io.Writer) error) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	return errors.Join(write(file), file.Close())
}

func writeCSV(output io.Writer, results []verify.Result) error {
	write, err := NewCSV(output)
	if err != nil {
		return err
	}
	for _, result := range results {
		if err := write(result); err != nil {
			return err
		}
	}
	return nil
}

func writeJSON(output io.Writer, results []verify.Result) error {
	encoder := json.NewEncoder(output)
	encoder.SetIndent("", "  ")
	return encoder.Encode(results)
}

func writeAddresses(output io.Writer, results []verify.Result) error {
	for _, result := range results {
		if _, err := fmt.Fprintln(output, result.Email); err != nil {
			return err
		}
	}
	return nil
}
