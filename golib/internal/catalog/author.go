package catalog

import (
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

// NormalizeAuthor chuẩn hoá tên tác giả: viết hoa chữ cái đầu mỗi từ
// theo quy tắc tiếng Việt, ví dụ "nguyễn nhật ánh" -> "Nguyễn Nhật Ánh".
func NormalizeAuthor(name string) string {
	return cases.Title(language.Vietnamese).String(name)
}
