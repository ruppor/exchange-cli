package convert

import (
	"math"
	"testing"

	"github.com/N729584/exchange-cli/internal/api"
)

func testRates() *api.Rates {
	return &api.Rates{
		Base: "EUR",
		Date: "2026-08-04",
		Rates: map[string]float64{
			"USD": 1.15,
			"GBP": 0.85,
		},
	}
}

func TestConvert(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		amount  float64
		targets []string
		want    []Conversion
		wantErr bool
	}{
		{
			name:    "single target",
			amount:  100,
			targets: []string{"usd"},
			want: []Conversion{
				{Amount: 100, From: "EUR", To: "USD", Rate: 1.15, Result: 115, Date: "2026-08-04"},
			},
		},
		{
			name:    "base to itself is identity",
			amount:  10,
			targets: []string{"EUR"},
			want: []Conversion{
				{Amount: 10, From: "EUR", To: "EUR", Rate: 1, Result: 10, Date: "2026-08-04"},
			},
		},
		{
			name:    "unknown currency errors",
			amount:  10,
			targets: []string{"XYZ"},
			wantErr: true,
		},
		{
			name:    "empty targets errors",
			amount:  10,
			targets: []string{"  "},
			wantErr: true,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := Convert(testRates(), tc.amount, tc.targets)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("got %d conversions, want %d", len(got), len(tc.want))
			}
			for i := range got {
				if !conversionsEqual(got[i], tc.want[i]) {
					t.Errorf("conversion[%d] = %+v, want %+v", i, got[i], tc.want[i])
				}
			}
		})
	}
}

func TestConvertNilRates(t *testing.T) {
	t.Parallel()

	if _, err := Convert(nil, 1, []string{"USD"}); err == nil {
		t.Fatal("expected error for nil rates")
	}
}

// conversionsEqual compares two conversions, allowing for floating-point noise.
func conversionsEqual(a, b Conversion) bool {
	const eps = 1e-9
	return a.From == b.From &&
		a.To == b.To &&
		a.Date == b.Date &&
		math.Abs(a.Amount-b.Amount) < eps &&
		math.Abs(a.Rate-b.Rate) < eps &&
		math.Abs(a.Result-b.Result) < eps
}
