package catalog

// OnShelf trả các sách còn trên kệ trong một slice MỚI.
//
// Bản lỗi (mục 3.1) lọc tại chỗ với out := books[:0]: out dùng chung mảng
// nền với books nên mỗi lần append ghi đè lên đầu vào của người gọi —
// sau khi lọc {Go 2, SQL 0, HTTP 1}, books[1] bị thay thành HTTP.
// Sửa: cấp phát mảng nền riêng bằng make(..., 0, len(books)).
func OnShelf(books []Book) []Book {
	out := make([]Book, 0, len(books))
	for _, b := range books {
		if b.Available > 0 {
			out = append(out, b)
		}
	}
	return out
}

// onShelfInPlace là bản LỖI giữ lại để minh hoạ aliasing (đừng dùng).
func onShelfInPlace(books []Book) []Book {
	out := books[:0]
	for _, b := range books {
		if b.Available > 0 {
			out = append(out, b)
		}
	}
	return out
}
