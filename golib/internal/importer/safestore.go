// Package importer nhập catalog đồng thời từ nhiều nguồn một cách an toàn.
package importer

import (
	"cmp"
	"slices"
	"sync"

	"github.com/thaipt-0042/golib/internal/catalog"
)

// SafeStore là kho riêng cho việc nhập: khoá theo ISBN, an toàn đồng thời.
// Khác MemoryStore của Bài 7 (khoá theo ID); nhập xong mới đưa vào Store.
type SafeStore struct {
	mu    sync.RWMutex
	books map[string]catalog.Book // khoá theo ISBN
}

// NewSafeStore tạo kho rỗng.
func NewSafeStore() *SafeStore {
	return &SafeStore{books: map[string]catalog.Book{}}
}

// Add trả false nếu ISBN đã tồn tại.
func (s *SafeStore) Add(b catalog.Book) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, dup := s.books[b.ISBN]; dup {
		return false
	}
	s.books[b.ISBN] = b
	return true
}

// Len trả số sách; RLock cho phép nhiều goroutine đọc cùng lúc.
func (s *SafeStore) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.books)
}

// Books trả bản sao các sách, sắp theo ISBN.
func (s *SafeStore) Books() []catalog.Book {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]catalog.Book, 0, len(s.books))
	for _, b := range s.books {
		out = append(out, b)
	}
	slices.SortFunc(out, func(a, b catalog.Book) int { return cmp.Compare(a.ISBN, b.ISBN) })
	return out
}
