package remind

import (
	"context"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestLoop(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel() // để goroutine Loop thoát trước khi Test xong
		var calls atomic.Int32
		go Loop(ctx, time.Hour, func(time.Time) { calls.Add(1) })

		time.Sleep(3*time.Hour + time.Minute) // đồng hồ giả
		synctest.Wait()
		if n := calls.Load(); n != 3 {
			t.Errorf("calls = %d, want 3", n)
		}
	})
}

func TestDueSoon(t *testing.T) {
	now := time.Date(2026, 10, 20, 9, 0, 0, 0, time.UTC)
	tests := []struct {
		name string
		due  time.Time
		want bool
	}{
		{"đã quá hạn", now.Add(-time.Hour), false},
		{"còn 36 giờ", now.Add(36 * time.Hour), true},
		{"còn 72 giờ", now.Add(72 * time.Hour), false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := DueSoon(tc.due, now, 48*time.Hour); got != tc.want {
				t.Errorf("DueSoon = %t, want %t", got, tc.want)
			}
		})
	}
}
