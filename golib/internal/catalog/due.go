package catalog

import (
	"time"
	_ "time/tzdata" // dự phòng: máy/container thiếu tzdata vẫn nạp được múi giờ
)

// VN là múi giờ Việt Nam; phí trễ hạn tính theo ngày lịch ở múi giờ này.
var VN = mustLoad("Asia/Ho_Chi_Minh")

func mustLoad(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

// DueDate: hạn trả = ngày mượn + LoanDays ngày lịch (giữ nguyên giờ).
func DueDate(borrowed time.Time) time.Time {
	return borrowed.AddDate(0, 0, LoanDays)
}

// dateOf lấy ngày lịch của t theo múi giờ loc (bỏ giờ phút).
// Không dùng Truncate(24*time.Hour): Truncate cắt theo UTC, sai 7 tiếng với VN.
func dateOf(t time.Time, loc *time.Location) time.Time {
	y, m, d := t.In(loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// LateDays: số ngày trễ theo ngày lịch VN.
func LateDays(due, returned time.Time) int {
	d, r := dateOf(due, VN), dateOf(returned, VN)
	if !r.After(d) {
		return 0
	}
	return int(r.Sub(d) / (24 * time.Hour))
}

// ReturnFee: phí trễ hạn khi trả lúc `returned` cho phiếu có hạn `due` (tối đa MaxFine).
func ReturnFee(due, returned time.Time) int {
	return LateFee(LateDays(due, returned))
}
