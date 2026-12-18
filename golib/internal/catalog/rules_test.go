package catalog

import "testing"

func TestLateFee(t *testing.T) {
	tests := []struct{ days, want int }{
		{-1, 0}, {0, 0}, {1, 5_000}, {3, 15_000},
		{20, 100_000}, {21, 100_000}, {30, 100_000},
	}
	for _, tc := range tests {
		if got := LateFee(tc.days); got != tc.want {
			t.Errorf("LateFee(%d) = %d, want %d", tc.days, got, tc.want)
		}
	}
}

func TestTotalFine(t *testing.T) {
	fees := []int{5_000, 15_000, 100_000}
	tests := []struct {
		name string
		got  int
		want int
	}{
		{"không đối số", TotalFine(), 0},
		{"hai đối số", TotalFine(5_000, 15_000), 20_000},
		{"truyền slice", TotalFine(fees...), 120_000},
	}
	for _, tc := range tests {
		if tc.got != tc.want {
			t.Errorf("%s: TotalFine = %d, want %d", tc.name, tc.got, tc.want)
		}
	}
}

func TestFeeInfo(t *testing.T) {
	if fee, capped := FeeInfo(25); fee != 100_000 || !capped {
		t.Errorf("FeeInfo(25) = %d %t, want 100000 true", fee, capped)
	}
	if fee, capped := FeeInfo(2); fee != 10_000 || capped {
		t.Errorf("FeeInfo(2) = %d %t, want 10000 false", fee, capped)
	}
}
