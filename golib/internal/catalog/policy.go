package catalog

// FeeRule là kiểu hàm tính phí theo số ngày trễ.
type FeeRule func(daysLate int) int

// PerDay tạo quy tắc phí theo ngày có trần.
func PerDay(rate, limit int) FeeRule {
	return func(d int) int {
		if d <= 0 {
			return 0
		}
		return min(d*rate, limit)
	}
}

// apply áp quy tắc cho nhiều phiếu (nhận hàm làm tham số).
func apply(rule FeeRule, days ...int) int {
	total := 0
	for _, d := range days {
		total += rule(d)
	}
	return total
}

// Các quy tắc phí dùng sẵn.
var (
	StandardRule = PerDay(FinePerDay, MaxFine) // 5.000 đ/ngày, trần 100.000 đ
	VIPRule      = PerDay(2_000, 40_000)       // 2.000 đ/ngày, trần 40.000 đ
	FreeRule     = FeeRule(func(int) int { return 0 })
)
