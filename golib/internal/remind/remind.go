// Package remind chạy vòng nhắc hạn trả sách định kỳ.
package remind

import (
	"context"
	"time"
)

// Loop: mỗi `every` gọi check một lần, dừng khi ctx bị huỷ.
func Loop(ctx context.Context, every time.Duration, check func(now time.Time)) {
	tk := time.NewTicker(every)
	defer tk.Stop() // dừng ngay khi thoát, thể hiện rõ ý định
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-tk.C:
			check(now)
		}
	}
}

// DueSoon: còn hạn và hạn trả nằm trong `within` tính từ now.
func DueSoon(due, now time.Time, within time.Duration) bool {
	left := due.Sub(now)
	return left > 0 && left <= within
}
