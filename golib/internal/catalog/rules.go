package catalog

// Genre là thể loại sách.
type Genre int

// Các thể loại; iota bắt đầu từ 0 trong mỗi khối const.
const (
	Fiction Genre = iota // 0
	Science              // 1
	History              // 2
	Tech                 // 3
)

// Quy tắc nghiệp vụ (hằng không kiểu).
const (
	MaxLoans   = 3       // số sách mượn tối đa cùng lúc
	LoanDays   = 14      // hạn trả (ngày)
	FinePerDay = 5_000   // phí trễ hạn mỗi ngày (đồng)
	MaxFine    = 100_000 // phí tối đa mỗi phiếu mượn
)

// LateFee tính phí trễ hạn cho số ngày trễ.
func LateFee(daysLate int) int {
	if daysLate <= 0 {
		return 0
	}
	return min(daysLate*FinePerDay, MaxFine)
}

// TotalFine cộng phí của nhiều phiếu mượn (hàm variadic).
func TotalFine(fees ...int) int {
	total := 0
	for _, f := range fees {
		total += f
	}
	return total
}

// FeeInfo trả về phí và cho biết phí đã chạm trần chưa (kết quả có tên).
func FeeInfo(daysLate int) (fee int, capped bool) {
	fee = LateFee(daysLate)
	capped = fee == MaxFine
	return fee, capped
}
