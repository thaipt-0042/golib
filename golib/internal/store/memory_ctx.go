package store

import (
	"cmp"
	"context"
	"fmt"
	"slices"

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
	if _, dup := s.isbns[b.ISBN]; dup {
		return catalog.Book{}, catalog.ErrDuplicate
	}
	b.ID = s.nextID
	s.nextID++
	b.Available = b.Copies
	s.books[b.ID] = b
	s.isbns[b.ISBN] = b.ID
	return b, nil
}

// DeleteBook xoá sách; không có ID trả catalog.ErrNotFound.
func (s *MemoryStore) DeleteBook(ctx context.Context, id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, ok := s.books[id]
	if !ok {
		return catalog.ErrNotFound
	}
	delete(s.books, id)
	delete(s.isbns, b.ISBN)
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
	now := Now(ctx)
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

// ImportBooks thêm nhiều sách: trùng ISBN (với kho hoặc trong lô) thì không thêm sách nào.
func (s *MemoryStore) ImportBooks(ctx context.Context, books []catalog.Book) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	seen := map[string]bool{}
	for i, b := range books {
		if _, dup := s.isbns[b.ISBN]; dup || seen[b.ISBN] {
			return fmt.Errorf("sách thứ %d (ISBN %s): %w", i, b.ISBN, catalog.ErrDuplicate)
		}
		seen[b.ISBN] = true
	}
	for _, b := range books {
		b.ID = s.nextID
		s.nextID++
		b.Available = b.Copies
		s.books[b.ID] = b
		s.isbns[b.ISBN] = b.ID
	}
	return nil
}
