package store

import (
	"context"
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

// BookStore (Store của Bài 7) ghép hai interface nhỏ bằng embedding interface.
// CLI vẫn dùng BookStore; từ Bài 13 lớp HTTP dùng Store có ctx bên dưới.
type BookStore interface {
	BookReader
	BookWriter
}

// Store là Store của Bài 7 nâng cấp cho HTTP: method nhận ctx, trả error.
// MemoryStore (Bài 13) và PGStore (Bài 15) cùng cài đặt interface này.
type Store interface {
	ListBooks(ctx context.Context) ([]catalog.Book, error)
	GetBook(ctx context.Context, id int) (catalog.Book, error)
	AddBook(ctx context.Context, b catalog.Book) (catalog.Book, error)
	DeleteBook(ctx context.Context, id int) error
	Borrow(ctx context.Context, bookID, memberID int) (catalog.Loan, error)
	ImportBooks(ctx context.Context, books []catalog.Book) error // tất cả hoặc không gì cả
}

// Pinger là store có kết nối cần kiểm tra (PGStore); dùng cho GET /health.
type Pinger interface {
	Ping(ctx context.Context) error
}

// CountAvailable chỉ biết BookStore, không biết MemoryStore.
func CountAvailable(s BookStore) int {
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
