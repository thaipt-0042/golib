package catalog

import (
	"fmt"
	"testing"
)

func TestLateFee(t *testing.T) {
	tests := []struct{ days, want int }{
		{-3, 0}, {0, 0}, {1, 5_000}, {19, 95_000}, {20, 100_000}, {45, 100_000},
	}
	for _, tc := range tests {
		t.Run(fmt.Sprintf("%d_ngày", tc.days), func(t *testing.T) {
			if got := LateFee(tc.days); got != tc.want {
				t.Errorf("LateFee(%d) = %d, want %d", tc.days, got, tc.want)
			}
		})
	}
}

func TestTotalLateFee(t *testing.T) {
	if got := TotalLateFee(0, 2, -1, 30); got != 110_000 {
		t.Errorf("TotalLateFee(0, 2, -1, 30) = %d, want 110000", got)
	}
	if got := TotalLateFee(); got != 0 {
		t.Errorf("TotalLateFee() = %d, want 0", got)
	}
}
