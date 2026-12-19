package catalog

import "time"

// Book là một đầu sách trong kho (các trường chuẩn của GoLib).
type Book struct {
	ID        int
	ISBN      string // 13 chữ số, duy nhất
	Title     string
	Author    string
	Year      int
	Genre     Genre // Fiction, Science, History, Tech (Bài 3)
	Copies    int   // tổng số bản
	Available int   // số bản còn trên kệ
}

// Member là bạn đọc.
type Member struct {
	ID          int
	Name, Email string
	JoinedAt    time.Time
}
