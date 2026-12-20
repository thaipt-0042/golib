package store

import (
	"fmt"

	"github.com/thaipt-0042/golib/internal/catalog"
)

// BookReader là phần chỉ đọc của kho sách.
type BookReader interface {
	Get(id int) (catalog.Book, bool)
	List() []catalog.Book // sắp xếp theo ID
}

// BookWriter là phần ghi của kho sách.
type BookWriter interface {
	Add(b catalog.Book) int     // trả ID mới
	Update(b catalog.Book) bool // false nếu ID không tồn tại
}

// Store ghép hai interface nhỏ bằng embedding interface.
type Store interface {
	BookReader
	BookWriter
}

// CountAvailable chỉ biết Store, không biết MemoryStore.
func CountAvailable(s Store) int {
	n := 0
	for _, b := range s.List() {
		n += b.Available
	}
	return n
}

// Report chỉ cần quyền đọc.
func Report(r BookReader) string {
	total, avail := 0, 0
	for _, b := range r.List() {
		total += b.Copies
		avail += b.Available
	}
	return fmt.Sprintf("%d/%d bản trên kệ", avail, total)
}
