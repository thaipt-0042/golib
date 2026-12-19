package catalog

// SampleBooks trả 5 sách mẫu dùng chung cho bài tập và CLI.
func SampleBooks() []Book {
	return []Book{
		{ID: 1, ISBN: "9786041000001", Title: "Dế Mèn phiêu lưu ký", Author: "Tô Hoài", Year: 1941, Genre: Fiction, Copies: 2, Available: 2},
		{ID: 2, ISBN: "9786041000002", Title: "Vũ trụ", Author: "Carl Sagan", Year: 2020, Genre: Science, Copies: 1, Available: 0},
		{ID: 3, ISBN: "9786041000003", Title: "Số Đỏ", Author: "Vũ Trọng Phụng", Year: 1936, Genre: Fiction, Copies: 3, Available: 1},
		{ID: 4, ISBN: "9786041000004", Title: "Đại Việt sử ký", Author: "Lê Văn Hưu", Year: 1479, Genre: History, Copies: 1, Available: 1},
		{ID: 5, ISBN: "9786041000005", Title: "Go", Author: "Alan Donovan", Year: 2023, Genre: Tech, Copies: 2, Available: 2},
	}
}
