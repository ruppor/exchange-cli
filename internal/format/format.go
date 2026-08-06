// Package format renders conversion results into textual output formats.
package format

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/N729584/exchange-cli/internal/convert"
)

// Format identifies a supported output format.
type Format string

const (
	// Table is an interactive Bubble Tea table (handled by the tui package).
	Table Format = "table"
	// Markdown renders a GitHub-flavored Markdown table.
	Markdown Format = "markdown"
	// CSV renders comma-separated values with a header row.
	CSV Format = "csv"
	// JSON renders an indented JSON array.
	JSON Format = "json"
	// Plain renders aligned, human-readable text.
	Plain Format = "plain"
)

// Parse converts a string into a Format, validating it.
func Parse(s string) (Format, error) {
	switch f := Format(strings.ToLower(strings.TrimSpace(s))); f {
	case Table, Markdown, CSV, JSON, Plain:
		return f, nil
	default:
		return "", fmt.Errorf("unsupported format %q (valid: table, markdown, csv, json, plain)", s)
	}
}

// Render writes the conversions to w in the requested format. The Table format
// is not a text format and returns an error here; callers should route it to
// the tui package instead.
func Render(w io.Writer, conversions []convert.Conversion, f Format) error {
	switch f {
	case Markdown:
		return renderMarkdown(w, conversions)
	case CSV:
		return renderCSV(w, conversions)
	case JSON:
		return renderJSON(w, conversions)
	case Plain:
		return renderPlain(w, conversions)
	case Table:
		return fmt.Errorf("table format must be rendered interactively")
	default:
		return fmt.Errorf("unsupported format %q", f)
	}
}

func renderMarkdown(w io.Writer, cs []convert.Conversion) error {
	var b strings.Builder
	if len(cs) > 0 {
		updated := "unknown"
		if !cs[0].FetchedAt.IsZero() {
			updated = cs[0].FetchedAt.Local().Format("2006-01-02 15:04:05")
		}
		fmt.Fprintf(&b, "### Currency Conversion - base %s\n", cs[0].From)
		fmt.Fprintf(&b, "##### Rates updated at: %s\n", updated)
	}
	b.WriteString("| Amount | From | To | Rate | Result | Date |\n")
	b.WriteString("| ---: | :---: | :---: | ---: | ---: | :---: |\n")
	for _, c := range cs {
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s |\n",
			trim(c.Amount), c.From, c.To, formatRate(c.Rate), trim(c.Result), c.Date)
	}
	_, err := io.WriteString(w, b.String())
	return err
}

func renderCSV(w io.Writer, cs []convert.Conversion) error {
	cw := csv.NewWriter(w)
	if err := cw.Write([]string{"amount", "from", "to", "rate", "result", "date"}); err != nil {
		return err
	}
	for _, c := range cs {
		row := []string{
			strconv.FormatFloat(c.Amount, 'f', -1, 64),
			c.From,
			c.To,
			strconv.FormatFloat(c.Rate, 'f', -1, 64),
			strconv.FormatFloat(c.Result, 'f', 2, 64),
			c.Date,
		}
		if err := cw.Write(row); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

func renderJSON(w io.Writer, cs []convert.Conversion) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(cs)
}

func renderPlain(w io.Writer, cs []convert.Conversion) error {
	var b strings.Builder
	for _, c := range cs {
		fmt.Fprintf(&b, "%s %s = %s %s  (rate %s, %s)\n",
			trim(c.Amount), c.From, trim(c.Result), c.To, formatRate(c.Rate), c.Date)
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// trim formats a monetary value with two decimals.
func trim(v float64) string {
	return strconv.FormatFloat(v, 'f', 2, 64)
}

// formatRate formats an exchange rate with up to six significant decimals.
func formatRate(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}
