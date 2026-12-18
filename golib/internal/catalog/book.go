package catalog

// Book là một đầu sách trong kho.
type Book struct {
	ISBN      string // 13 chữ số, duy nhất
	Title     string
	Copies    int // tổng số bản
	Available int // số bản còn trên kệ
}
