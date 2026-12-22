package catalog

import (
	"fmt"
	"testing"
	"time"
)

func TestLateFeeByDate(t *testing.T) {
	borrowed := time.Date(2026, time.October, 8, 9, 30, 0, 0, VN)
	due := DueDate(borrowed) // 22/10/2026 09:30 VN
	tests := []struct {
		name     string
		returned time.Time
		days     int
		fee      int
	}{
		{"đúng hạn 20:00 ngày hạn", time.Date(2026, 10, 22, 20, 0, 0, 0, VN), 0, 0},
		{"00:05 ngày hôm sau", time.Date(2026, 10, 23, 0, 5, 0, 0, VN), 1, 5_000},
		{"trễ 3 ngày", time.Date(2026, 10, 25, 10, 0, 0, 0, VN), 3, 15_000},
		{"trễ 30 ngày", time.Date(2026, 11, 21, 8, 0, 0, 0, VN), 30, 100_000},
		{"17:30 UTC ngày hạn = 00:30 VN hôm sau", time.Date(2026, 10, 22, 17, 30, 0, 0, time.UTC), 1, 5_000},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			days, fee := LateDays(due, tc.returned), ReturnFee(due, tc.returned)
			t.Log(fmt.Sprintf("%d ngày/%d đ", days, fee))
			if days != tc.days || fee != tc.fee {
				t.Errorf("got %d ngày/%d đ, want %d ngày/%d đ", days, fee, tc.days, tc.fee)
			}
		})
	}
	if got := due.Format("02/01/2006"); got != "22/10/2026" {
		t.Errorf("DueDate = %s", got)
	}
}
