package catalog

// Book là một đầu sách trong kho.
type Book struct {
	ISBN      string // 13 chữ số, duy nhất
	Title     string
	Year      int // năm xuất bản
	Copies    int // tổng số bản
	Available int // số bản còn trên kệ
}

// Member là bạn đọc.
type Member struct {
	ID   int
	Name string
}
