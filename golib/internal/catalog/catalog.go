// Package catalog chứa kiểu và quy tắc nghiệp vụ của GoLib.
package catalog

// titles là danh sách đầu sách (unexported).
var titles []string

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
