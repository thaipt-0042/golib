package catalog

import "fmt"

// Library quản lý mượn/trả trên các sách đang có.
type Library struct {
	books map[int]*Book
	loans map[int]int // memberID -> số sách đang mượn
}

// NewLibrary tạo thư viện từ các con trỏ sách (sửa Available trực tiếp).
func NewLibrary(books ...*Book) *Library {
	l := &Library{books: map[int]*Book{}, loans: map[int]int{}}
	for _, b := range books {
		l.books[b.ID] = b
	}
	return l
}

// Borrow cho bạn đọc memberID mượn sách bookID.
// Lỗi trả về là *LoanError bọc sentinel (kèm ngữ cảnh bằng %w).
func (l *Library) Borrow(bookID, memberID int) error {
	b, ok := l.books[bookID]
	if !ok {
		return &LoanError{"borrow", memberID, bookID,
			fmt.Errorf("book %d: %w", bookID, ErrNotFound)}
	}
	if l.loans[memberID] >= MaxLoans {
		return &LoanError{"borrow", memberID, bookID,
			fmt.Errorf("member %d has %d books: %w", memberID, l.loans[memberID], ErrLimitReached)}
	}
	if b.Available == 0 {
		return &LoanError{"borrow", memberID, bookID,
			fmt.Errorf("%q: %w", b.Title, ErrNoCopies)}
	}
	b.Available--
	l.loans[memberID]++
	return nil // nil tường minh, không trả biến *LoanError nil
}

// Return ghi nhận bạn đọc trả sách.
func (l *Library) Return(bookID, memberID int) error {
	b, ok := l.books[bookID]
	if !ok {
		return &LoanError{"return", memberID, bookID,
			fmt.Errorf("book %d: %w", bookID, ErrNotFound)}
	}
	if l.loans[memberID] > 0 {
		l.loans[memberID]--
	}
	b.Return()
	return nil
}

// Add đưa thêm một sách vào thư viện.
func (l *Library) Add(b *Book) { l.books[b.ID] = b }

// Book trả con trỏ tới sách theo ID (nil nếu không có).
func (l *Library) Book(id int) *Book { return l.books[id] }
