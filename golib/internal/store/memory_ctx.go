package store

import (
	"cmp"
	"context"
	"slices"
	"time"

	"github.com/thaipt-0042/golib/internal/catalog"
)

// ListBooks trả mọi sách theo ID.
func (s *MemoryStore) ListBooks(ctx context.Context) ([]catalog.Book, error) {
	return s.List(), nil
}

// GetBook trả catalog.ErrNotFound khi không có ID.
func (s *MemoryStore) GetBook(ctx context.Context, id int) (catalog.Book, error) {
	b, ok := s.Get(id)
	if !ok {
		return catalog.Book{}, catalog.ErrNotFound
	}
	return b, nil
}

// AddBook thêm sách mới (ID do kho cấp); trùng ISBN trả catalog.ErrDuplicate.
func (s *MemoryStore) AddBook(ctx context.Context, b catalog.Book) (catalog.Book, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, old := range s.books {
		if old.ISBN == b.ISBN {
			return catalog.Book{}, catalog.ErrDuplicate
		}
	}
	b.ID = s.nextID
	s.nextID++
	b.Available = b.Copies
	s.books[b.ID] = b
	return b, nil
}

// DeleteBook xoá sách; không có ID trả catalog.ErrNotFound.
func (s *MemoryStore) DeleteBook(ctx context.Context, id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.books[id]; !ok {
		return catalog.ErrNotFound
	}
	delete(s.books, id)
	return nil
}

// Borrow áp quy tắc mượn: tối đa MaxLoans phiếu đang mở, không mượn khi hết bản.
func (s *MemoryStore) Borrow(ctx context.Context, bookID, memberID int) (catalog.Loan, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, ok := s.books[bookID]
	if !ok {
		return catalog.Loan{}, catalog.ErrNotFound
	}
	active := 0
	for _, l := range s.loans {
		if l.MemberID == memberID && !l.IsReturned() {
			active++
		}
	}
	if active >= catalog.MaxLoans {
		return catalog.Loan{}, catalog.ErrLimitReached
	}
	if b.Available == 0 {
		return catalog.Loan{}, catalog.ErrNoCopies
	}
	b.Available--
	s.books[bookID] = b
	now := time.Now()
	l := catalog.Loan{ID: len(s.loans) + 1, BookID: bookID, MemberID: memberID, BorrowedAt: now, DueAt: catalog.DueDate(now)}
	s.loans = append(s.loans, l)
	return l, nil
}

// Loans trả các phiếu đã tạo qua Borrow, theo ID.
func (s *MemoryStore) Loans() []catalog.Loan {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := slices.Clone(s.loans)
	slices.SortFunc(out, func(a, b catalog.Loan) int { return cmp.Compare(a.ID, b.ID) })
	return out
}
