package output

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/alyx/aloc/internal/counter"
	"github.com/alyx/aloc/internal/report"
)

// writeTable renders the classic cloc-style summary table.
func writeTable(w io.Writer, r *report.Report) error {
	return writeTableWithOptions(w, r, Options{})
}

func writeTableWithOptions(w io.Writer, r *report.Report, opts Options) error {
	formatNumber := func(n int) string { return formatInteger(int64(n), opts) }

	// Column widths, widened as needed by long names or large counts.
	nameW, colW := 22, 12
	widen := func(name string, s counter.Stats) {
		nameW = max(nameW, utf8.RuneCountInString(name)+2)
		for _, v := range []int{s.Files, s.Blank, s.Comment, s.Code} {
			colW = max(colW, utf8.RuneCountInString(formatNumber(v))+2)
		}
	}
	for _, ls := range r.Languages {
		widen(ls.Name, ls.Stats)
	}
	widen("Total", r.Totals)

	var b strings.Builder
	rule := strings.Repeat("-", nameW+4*colW) + "\n"
	row := func(name, files, blank, comment, code string) {
		fmt.Fprintf(&b, "%-*s%*s%*s%*s%*s\n", nameW, name, colW, files, colW, blank, colW, comment, colW, code)
	}
	stats := func(name string, s counter.Stats) {
		row(name, formatNumber(s.Files), formatNumber(s.Blank), formatNumber(s.Comment), formatNumber(s.Code))
	}

	b.WriteString(rule)
	row("Language", "Files", "Blank", "Comment", "Code")
	b.WriteString(rule)
	for _, ls := range r.Languages {
		stats(ls.Name, ls.Stats)
		for _, f := range ls.Detail {
			fmt.Fprintf(&b, "  %-*s%*s%*s%*s\n", nameW+colW-2, f.Path,
				colW, formatNumber(f.Blank), colW, formatNumber(f.Comment), colW, formatNumber(f.Code))
		}
	}
	b.WriteString(rule)
	stats("Total", r.Totals)
	b.WriteString(rule)
	if c := r.Cost; c != nil {
		// Match scc's whole-dollar display and default currency grouping.
		if opts.Separator == "" {
			opts.Separator = ","
		}
		dollars := formatInteger(int64(c.USD), opts)
		fmt.Fprintf(&b, "Estimated Cost to Develop (%s) $%s\n", c.Model, dollars)
		fmt.Fprintf(&b, "Estimated Schedule Effort (%s) %.2f months\n", c.Model, c.ScheduleMonths)
		fmt.Fprintf(&b, "Estimated People Required (%s) %.2f\n", c.Model, c.People)
		b.WriteString(rule)
	}

	_, err := io.WriteString(w, b.String())
	return err
}

// Dollar estimates can exceed 32 bits even when line counts fit in an int.
func formatInteger(n int64, opts Options) string {
	compactDigits := opts.CompactDigits
	if compactDigits == 0 {
		compactDigits = 5
	}
	raw := strconv.FormatInt(n, 10)
	if opts.Compact && len(raw) >= compactDigits && n >= 1000 {
		return compactNumber(n)
	}
	if opts.Separator == "" {
		return raw
	}
	return groupNumber(raw, opts.Separator)
}

func groupNumber(raw, separator string) string {
	start := 0
	if strings.HasPrefix(raw, "-") {
		start = 1
	}
	digits := len(raw) - start
	if digits <= 3 {
		return raw
	}

	var b strings.Builder
	b.Grow(len(raw) + (digits-1)/3*len(separator))
	b.WriteString(raw[:start])
	first := digits % 3
	if first == 0 {
		first = 3
	}
	b.WriteString(raw[start : start+first])
	for i := start + first; i < len(raw); i += 3 {
		b.WriteString(separator)
		b.WriteString(raw[i : i+3])
	}
	return b.String()
}

func compactNumber(value int64) string {
	units := [...]struct {
		divisor int64
		suffix  string
	}{
		{1_000_000_000_000_000_000, "Qi"},
		{1_000_000_000_000_000, "Q"},
		{1_000_000_000_000, "T"},
		{1_000_000_000, "B"},
		{1_000_000, "M"},
		{1_000, "K"},
	}

	for i, unit := range units {
		if value < unit.divisor {
			continue
		}
		scaled := float64(value) / float64(unit.divisor)
		// Avoid awkward results such as 1000K after rounding.
		if scaled >= 999.95 && i > 0 {
			unit = units[i-1]
			scaled = float64(value) / float64(unit.divisor)
		}
		formatted := strconv.FormatFloat(scaled, 'f', 1, 64)
		return strings.TrimSuffix(formatted, ".0") + unit.suffix
	}
	return strconv.FormatInt(value, 10)
}
