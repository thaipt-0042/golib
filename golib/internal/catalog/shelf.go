package catalog

// Borrow giảm số bản còn trên kệ qua con trỏ; trả false nếu đã hết.
func Borrow(available *int) bool {
	if *available == 0 {
		return false
	}
	*available-- // sửa biến gốc qua con trỏ
	return true
}

// Return tăng số bản còn trên kệ, không vượt quá tổng số bản.
func Return(available *int, copies int) {
	*available = min(*available+1, copies)
}

// BorrowByValue là phiên bản SAI để so sánh: available là bản sao,
// giảm nó không ảnh hưởng biến của người gọi (Go luôn truyền tham trị).
func BorrowByValue(available int) bool {
	if available == 0 {
		return false
	}
	_ = available - 1 // chỉ là bản sao: có giảm cũng vô tác dụng với người gọi
	return true
}
