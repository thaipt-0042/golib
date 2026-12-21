package catalog

import "fmt"

// Kiểm tra lúc biên dịch: Book và Genre thoả fmt.Stringer.
var (
	_ fmt.Stringer = Book{}
	_ fmt.Stringer = Genre(0)
)

// Valid: method trên kiểu không phải struct.
func (g Genre) Valid() bool { return g >= Fiction && g <= Tech }

// String cho Genre; giá trị ngoài khoảng in dạng Genre(n).
func (g Genre) String() string {
	switch g {
	case Fiction:
		return "Fiction"
	case Science:
		return "Science"
	case History:
		return "History"
	case Tech:
		return "Tech"
	}
	return fmt.Sprintf("Genre(%d)", int(g))
}

// IsAvailable: value receiver vì chỉ đọc.
func (b Book) IsAvailable() bool { return b.Available > 0 }

// Label trả "Tên (năm)".
func (b Book) Label() string {
	return fmt.Sprintf("%s (%d)", b.Title, b.Year)
}

// String trả dạng #<ID> <Tên> (<năm>) [<thể loại>] <còn>/<tổng>.
func (b Book) String() string {
	return fmt.Sprintf("#%d %s [%v] %d/%d",
		b.ID, b.Label(), b.Genre, b.Available, b.Copies)
}

// Borrow: pointer receiver vì sửa bản gốc; trả false khi hết bản.
func (b *Book) Borrow() bool {
	if b.Available == 0 {
		return false
	}
	b.Available--
	return true
}

// Return tăng số bản trên kệ, không vượt Copies.
func (b *Book) Return() {
	if b.Available < b.Copies {
		b.Available++
	}
}

// ParseGenre đổi tên thể loại (như Genre.String) về Genre.
func ParseGenre(s string) (Genre, error) {
	for g := Fiction; g <= Tech; g++ {
		if g.String() == s {
			return g, nil
		}
	}
	return 0, fmt.Errorf("thể loại %q không hợp lệ", s)
}
