package handler

import "testing"

func TestFormatCurrency(t *testing.T) {
	for in, want := range map[float64]string{
		0:        "$0.00",
		12.5:     "$12.50",
		-50:      "-$50.00",
		-0.001:   "$0.00", // rounds to zero: no stray minus sign
		1234.567: "$1234.57",
	} {
		if got := formatCurrency(in); got != want {
			t.Errorf("formatCurrency(%v) = %q, want %q", in, got, want)
		}
	}
}
