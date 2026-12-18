package catalog

// NewIDGen trả về closure sinh ID tăng dần bắt đầu từ start.
// Mỗi lần gọi NewIDGen tạo một biến next riêng.
func NewIDGen(start int) func() int {
	next := start
	return func() int {
		id := next
		next++ // sửa biến của hàm bao ngoài
		return id
	}
}
