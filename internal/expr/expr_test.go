package expr

import (
	"math"
	"testing"
)

func TestEval(t *testing.T) {
	t.Parallel()

	cases := []struct {
		in      string
		want    float64
		wantErr bool
	}{
		{in: "100", want: 100},
		{in: "300 + 400", want: 700},
		{in: "(300 + 400) - 4%", want: 672},
		{in: "(300+400)-4%", want: 672},
		{in: "700 + 4%", want: 728},
		{in: "200 * 50%", want: 100},
		{in: "100 / 25%", want: 400},
		{in: "50%", want: 0.5},
		{in: "2 * (3 + 4)", want: 14},
		{in: "-5 + 10", want: 5},
		{in: "10.5 * 2", want: 21},
		{in: "1 / 0", wantErr: true},
		{in: "", wantErr: true},
		{in: "1 +", wantErr: true},
		{in: "(1 + 2", wantErr: true},
		{in: "abc", wantErr: true},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.in, func(t *testing.T) {
			t.Parallel()

			got, err := Eval(tc.in)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("Eval(%q): expected error, got %v", tc.in, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("Eval(%q): unexpected error: %v", tc.in, err)
			}
			if math.Abs(got-tc.want) > 1e-9 {
				t.Errorf("Eval(%q) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}
