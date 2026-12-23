package catalog

import "time"

// Book là một đầu sách trong kho (các trường chuẩn của GoLib).
type Book struct {
	ID        int    `json:"id"`
	ISBN      string `json:"isbn"` // 13 chữ số, duy nhất
	Title     string `json:"title"`
	Author    string `json:"author,omitempty"`
	Year      int    `json:"year,omitzero"` // 0 = chưa rõ năm
	Genre     Genre  `json:"genre"`         // "fiction" | "science" | "history" | "tech"
	Copies    int    `json:"copies"`        // tổng số bản
	Available int    `json:"available"`     // số bản còn trên kệ
}

// Member là bạn đọc.
type Member struct {
	ID          int
	Name, Email string
	JoinedAt    time.Time
}
