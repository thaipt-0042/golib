package catalog

import "testing"

func TestApply(t *testing.T) {
	days := []int{1, 3, 30}
	tests := []struct {
		name string
		rule FeeRule
		want int
	}{
		{"chuẩn", StandardRule, 120_000},
		{"VIP", VIPRule, 48_000},
		{"miễn phí", FreeRule, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := apply(tc.rule, days...); got != tc.want {
				t.Errorf("apply(%s) = %d, want %d", tc.name, got, tc.want)
			}
		})
	}
}

// LateFee có thể viết lại bằng PerDay(FinePerDay, MaxFine):
// hai cách cho cùng kết quả trên mọi trường hợp của TestLateFee.
func TestPerDayMatchesLateFee(t *testing.T) {
	rule := PerDay(FinePerDay, MaxFine)
	for _, d := range []int{-1, 0, 1, 3, 20, 21, 30} {
		if rule(d) != LateFee(d) {
			t.Errorf("ngày %d: PerDay = %d, LateFee = %d", d, rule(d), LateFee(d))
		}
	}
}
