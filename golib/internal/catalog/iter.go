package catalog

import "iter"

// OnShelfSeq duyệt các sách còn trên kệ (Available > 0), không tạo slice mới.
func OnShelfSeq(books []Book) iter.Seq[Book] {
	return func(yield func(Book) bool) {
		for _, b := range books {
			if b.Available == 0 {
				continue
			}
			if !yield(b) { // vòng for bên ngoài đã break
				return
			}
		}
	}
}

// Indexed trả cặp (số thứ tự từ 1, tên sách).
func Indexed(books []Book) iter.Seq2[int, string] {
	return func(yield func(int, string) bool) {
		for i, b := range books {
			if !yield(i+1, b.Title) {
				return
			}
		}
	}
}
