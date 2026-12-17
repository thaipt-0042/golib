package catalog

import "fmt"

// MaxLoans là số sách tối đa một bạn đọc được mượn (exported).
const MaxLoans = 3

// titles là danh sách đầu sách (unexported).
var titles []string

func init() {
	fmt.Println("catalog: init")
}

// Add thêm một đầu sách (exported).
func Add(t string) {
	titles = append(titles, normalize(t))
}

// Count trả về số đầu sách hiện có.
func Count() int {
	return len(titles)
}

func normalize(s string) string {
	return s
}
