package catalog

// LateFee tính phí trễ hạn: 0 khi đúng hạn, FinePerDay mỗi ngày, tối đa MaxFine.
func LateFee(daysLate int) int {
	switch { // switch không biểu thức = switch true
	case daysLate <= 0:
		return 0
	case daysLate*FinePerDay >= MaxFine:
		return MaxFine
	default:
		return daysLate * FinePerDay
	}
}

// TotalLateFee nhận số ngày trễ của nhiều phiếu và cộng phí;
// phiếu đúng hạn (<= 0 ngày) được bỏ qua bằng continue.
func TotalLateFee(days ...int) int {
	total := 0
	for _, d := range days {
		if d <= 0 {
			continue
		}
		total += LateFee(d)
	}
	return total
}
