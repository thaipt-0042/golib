package catalog

import (
	"fmt"
	"slices"
	"sync"
	"time"
)

// Library quản lý mượn/trả trên các sách đang có.
type Library struct {
	mu     sync.Mutex // CLI và goroutine nhắc hạn (Bài 11) dùng chung
	books  map[int]*Book
	loans  map[int]int // memberID -> số sách đang mượn
	ledger []*Loan     // mọi phiếu mượn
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
	_, err := l.BorrowAt(bookID, memberID, time.Now())
	return err
}

// BorrowAt cho mượn tại thời điểm at, tạo phiếu với DueAt = DueDate(at).
func (l *Library) BorrowAt(bookID, memberID int, at time.Time) (Loan, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := l.borrowLocked(bookID, memberID); err != nil {
		return Loan{}, err
	}
	loan := &Loan{ID: len(l.ledger) + 1, BookID: bookID, MemberID: memberID, BorrowedAt: at, DueAt: DueDate(at)}
	l.ledger = append(l.ledger, loan)
	return *loan, nil
}

func (l *Library) borrowLocked(bookID, memberID int) error {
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
	_, err := l.ReturnAt(bookID, memberID, time.Now())
	return err
}

// ReturnAt trả sách tại thời điểm at; nếu bạn đọc có phiếu đang mở cho sách này
// thì đóng phiếu (ReturnedAt = at) và trả về phiếu đó.
func (l *Library) ReturnAt(bookID, memberID int, at time.Time) (Loan, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	b, ok := l.books[bookID]
	if !ok {
		return Loan{}, &LoanError{"return", memberID, bookID,
			fmt.Errorf("book %d: %w", bookID, ErrNotFound)}
	}
	if l.loans[memberID] > 0 {
		l.loans[memberID]--
	}
	b.Return()
	for _, ln := range l.ledger {
		if ln.BookID == bookID && ln.MemberID == memberID && !ln.IsReturned() {
			ln.MarkReturned(at)
			return *ln, nil
		}
	}
	return Loan{}, nil
}

// Loans trả bản sao mọi phiếu (theo thứ tự tạo).
func (l *Library) Loans() []Loan {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]Loan, 0, len(l.ledger))
	for _, ln := range l.ledger {
		out = append(out, *ln)
	}
	return out
}

// LoadLoans nạp lại các phiếu đã lưu (cập nhật bộ đếm phiếu đang mở).
func (l *Library) LoadLoans(loans []Loan) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, ln := range loans {
		ln := ln
		l.ledger = append(l.ledger, &ln)
		if !ln.IsReturned() {
			l.loans[ln.MemberID]++
		}
	}
	slices.SortFunc(l.ledger, func(a, b *Loan) int { return a.ID - b.ID })
}

// Overdue trả các phiếu chưa trả đã quá hạn tính đến now.
func (l *Library) Overdue(now time.Time) []Loan {
	var out []Loan
	for _, ln := range l.Loans() {
		if !ln.IsReturned() && LateDays(ln.DueAt, now) > 0 {
			out = append(out, ln)
		}
	}
	return out
}

// Title trả tên sách theo ID (an toàn đồng thời).
func (l *Library) Title(bookID int) string {
	l.mu.Lock()
	defer l.mu.Unlock()
	if b, ok := l.books[bookID]; ok {
		return b.Title
	}
	return fmt.Sprintf("sách %d", bookID)
}

// Add đưa thêm một sách vào thư viện.
func (l *Library) Add(b *Book) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.books[b.ID] = b
}

// Book trả bản sao sách theo ID.
func (l *Library) Book(id int) (Book, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	b, ok := l.books[id]
	if !ok {
		return Book{}, false
	}
	return *b, true
}

// SetBook ghi đè dữ liệu sách đã có (đồng bộ từ kho).
func (l *Library) SetBook(b Book) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if p, ok := l.books[b.ID]; ok {
		*p = b
		return
	}
	l.books[b.ID] = &b
}
