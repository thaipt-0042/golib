package store

import (
	"cmp"
	"slices"

	"github.com/thaipt-0042/golib/internal/catalog"
)

// Kiểm tra lúc biên dịch: *MemoryStore thoả Store.
var _ Store = (*MemoryStore)(nil)

// MemoryStore lưu sách trong map, cấp ID tăng dần.
type MemoryStore struct {
	books  map[int]catalog.Book
	nextID int
}

// NewMemoryStore tạo kho rỗng, ID bắt đầu từ 1.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{books: map[int]catalog.Book{}, nextID: 1}
}

// Add gán ID mới cho sách và lưu lại.
// Sách đã có ID (> 0, ví dụ nạp từ file) giữ nguyên ID đó.
func (s *MemoryStore) Add(b catalog.Book) int {
	if b.ID <= 0 {
		b.ID = s.nextID
	}
	s.nextID = max(s.nextID, b.ID+1)
	s.books[b.ID] = b
	return b.ID
}

// Get tra sách theo ID.
func (s *MemoryStore) Get(id int) (catalog.Book, bool) {
	b, ok := s.books[id]
	return b, ok
}

// Update ghi đè sách đã có; ID lạ trả false.
func (s *MemoryStore) Update(b catalog.Book) bool {
	if _, ok := s.books[b.ID]; !ok {
		return false
	}
	s.books[b.ID] = b
	return true
}

// List trả mọi sách sắp xếp theo ID (thứ tự map là ngẫu nhiên).
func (s *MemoryStore) List() []catalog.Book {
	out := make([]catalog.Book, 0, len(s.books))
	for _, b := range s.books {
		out = append(out, b)
	}
	slices.SortFunc(out, func(a, b catalog.Book) int {
		return cmp.Compare(a.ID, b.ID)
	})
	return out
}
