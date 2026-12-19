package catalog

// TitlesGrow không cấp phát trước: out bắt đầu với cap 0 nên append phải
// cấp phát lại mỗi khi đầy (cap tăng dần 1, 2, 4, 8, ...), mỗi lần là một
// allocation mới và chép lại dữ liệu cũ -> nhiều allocs/op và B/op lớn hơn.
func TitlesGrow(books []Book) []string {
	var out []string
	for _, b := range books {
		out = append(out, b.Title)
	}
	return out
}

// TitlesPrealloc biết trước số phần tử nên cấp phát đúng một lần.
func TitlesPrealloc(books []Book) []string {
	out := make([]string, 0, len(books))
	for _, b := range books {
		out = append(out, b.Title)
	}
	return out
}

// IndexByISBN dựng map với gợi ý dung lượng để tránh rehash khi lớn dần.
func IndexByISBN(books []Book) map[string]Book {
	m := make(map[string]Book, len(books))
	for _, b := range books {
		m[b.ISBN] = b
	}
	return m
}
