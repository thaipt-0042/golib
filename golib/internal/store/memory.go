package store

import (
	"cmp"
	"slices"
	"sync"

	"github.com/thaipt-0042/golib/internal/catalog"
)

// Kiểm tra lúc biên dịch: *MemoryStore thoả cả BookStore (CLI) lẫn Store (HTTP).
var (
	_ BookStore = (*MemoryStore)(nil)
	_ Store     = (*MemoryStore)(nil)
)

// MemoryStore lưu sách trong map, cấp ID tăng dần.
type MemoryStore struct {
	mu     sync.RWMutex // handler HTTP chạy đồng thời
	books  map[int]catalog.Book
	nextID int
	loans  []catalog.Loan // phiếu mượn tạo qua Borrow (HTTP)
	isbns  map[string]int // ISBN -> ID, tra trùng nhanh khi nhập số lượng lớn
}

// NewMemoryStore tạo kho rỗng, ID bắt đầu từ 1.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{books: map[int]catalog.Book{}, nextID: 1, isbns: map[string]int{}}
}

// Add gán ID mới cho sách và lưu lại.
// Sách đã có ID (> 0, ví dụ nạp từ file) giữ nguyên ID đó.
func (s *MemoryStore) Add(b catalog.Book) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if b.ID <= 0 {
		b.ID = s.nextID
	}
	s.nextID = max(s.nextID, b.ID+1)
	s.books[b.ID] = b
	s.isbns[b.ISBN] = b.ID
	return b.ID
}

// Get tra sách theo ID.
func (s *MemoryStore) Get(id int) (catalog.Book, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, ok := s.books[id]
	return b, ok
}

// Update ghi đè sách đã có; ID lạ trả false.
func (s *MemoryStore) Update(b catalog.Book) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.books[b.ID]; !ok {
		return false
	}
	s.books[b.ID] = b
	s.isbns[b.ISBN] = b.ID
	return true
}

// List trả mọi sách sắp xếp theo ID (thứ tự map là ngẫu nhiên).
func (s *MemoryStore) List() []catalog.Book {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]catalog.Book, 0, len(s.books))
	for _, b := range s.books {
		out = append(out, b)
	}
	slices.SortFunc(out, func(a, b catalog.Book) int {
		return cmp.Compare(a.ID, b.ID)
	})
	return out
}

// Replace thay toàn bộ nội dung kho (dùng khi nạp lại catalog từ file).
func (s *MemoryStore) Replace(books []catalog.Book) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.books = map[int]catalog.Book{}
	s.isbns = map[string]int{}
	s.nextID = 1
	for _, b := range books {
		if b.ID <= 0 {
			b.ID = s.nextID
		}
		s.nextID = max(s.nextID, b.ID+1)
		s.books[b.ID] = b
		s.isbns[b.ISBN] = b.ID
	}
}
