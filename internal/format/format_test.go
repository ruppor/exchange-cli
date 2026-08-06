package format

import (
	"strings"
	"testing"

	"github.com/N729584/exchange-cli/internal/convert"
)

func sample() []convert.Conversion {
	return []convert.Conversion{
		{Amount: 100, From: "EUR", To: "USD", Rate: 1.15, Result: 115, Date: "2026-08-04"},
	}
}

func TestParse(t *testing.T) {
	t.Parallel()

	for _, in := range []string{"table", "Markdown", " csv ", "JSON", "plain"} {
		if _, err := Parse(in); err != nil {
			t.Errorf("Parse(%q) unexpected error: %v", in, err)
		}
	}
	if _, err := Parse("xml"); err == nil {
		t.Error("expected error for unsupported format")
	}
}

func TestRenderFormats(t *testing.T) {
	t.Parallel()

	cases := []struct {
		format   Format
		contains []string
	}{
		{Markdown, []string{"| Amount |", "| 100.00 | EUR | USD |"}},
		{CSV, []string{"amount,from,to,rate,result,date", "100,EUR,USD,1.15,115.00,2026-08-04"}},
		{JSON, []string{`"from": "EUR"`, `"to": "USD"`}},
		{Plain, []string{"100.00 EUR = 115.00 USD"}},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(string(tc.format), func(t *testing.T) {
			t.Parallel()

			var b strings.Builder
			if err := Render(&b, sample(), tc.format); err != nil {
				t.Fatalf("Render: %v", err)
			}
			out := b.String()
			for _, want := range tc.contains {
				if !strings.Contains(out, want) {
					t.Errorf("output missing %q\n---\n%s", want, out)
				}
			}
		})
	}
}

func TestRenderTableIsError(t *testing.T) {
	t.Parallel()

	var b strings.Builder
	if err := Render(&b, sample(), Table); err == nil {
		t.Fatal("expected error rendering table as text")
	}
}
