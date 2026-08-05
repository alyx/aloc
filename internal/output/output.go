// Package output renders a report. New formats are one entry in the
// formatters map; nothing outside this package changes to add one.
package output

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/alyx/aloc/internal/report"
)

// Formatter renders a report to w.
type Formatter func(w io.Writer, r *report.Report) error

// Options controls presentation details for human-readable output. Structured
// formats intentionally ignore these options and keep their numeric fields as
// numbers.
type Options struct {
	Separator     string
	Compact       bool
	CompactDigits int
}

var formatters = map[string]Formatter{
	"table": writeTable,
	"json":  writeJSON,
	"yaml":  writeYAML,
}

// Get returns the formatter for name, or an error listing valid names.
func Get(name string) (Formatter, error) {
	if f, ok := formatters[name]; ok {
		return f, nil
	}
	names := make([]string, 0, len(formatters))
	for n := range formatters {
		names = append(names, n)
	}
	slices.Sort(names)
	return nil, fmt.Errorf("unknown format %q (available: %s)", name, strings.Join(names, ", "))
}

// GetWithOptions returns a formatter configured with presentation options.
// Options only affect the table formatter; JSON and YAML remain machine-readable.
func GetWithOptions(name string, opts Options) (Formatter, error) {
	f, err := Get(name)
	if err != nil {
		return nil, err
	}
	if name != "table" {
		return f, nil
	}
	return func(w io.Writer, r *report.Report) error {
		return writeTableWithOptions(w, r, opts)
	}, nil
}
