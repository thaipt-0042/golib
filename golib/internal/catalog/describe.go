package catalog

import "fmt"

// Describe mô tả giá trị bất kỳ bằng type switch.
func Describe(v any) string {
	switch x := v.(type) {
	case nil:
		return "nil"
	case int:
		return fmt.Sprintf("int %d", x)
	case string:
		return fmt.Sprintf("string %q", x)
	case fmt.Stringer: // mọi kiểu có String() string
		return "Stringer " + x.String()
	default:
		return fmt.Sprintf("kiểu khác %T", x)
	}
}

// EBook nhúng Book: trường và method của Book được đẩy lên EBook.
type EBook struct {
	Book
	FileSizeMB int
}

// String của EBook "che" Book.String và in thêm dung lượng.
func (e EBook) String() string {
	return fmt.Sprintf("%s [ebook %dMB]", e.Book.String(), e.FileSizeMB)
}
