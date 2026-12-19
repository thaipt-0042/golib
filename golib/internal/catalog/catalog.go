// Package catalog chứa kiểu và quy tắc nghiệp vụ của GoLib.
package catalog

import (
	"cmp"
	"errors"
	"slices"
)

// ErrDuplicate báo ISBN đã có trong catalog.
var ErrDuplicate = errors.New("trùng ISBN")

// Catalog giữ slice sách (giữ thứ tự thêm) và map chỉ mục ISBN -> vị trí.
type Catalog struct {
	books  []Book
	byISBN map[string]int
}

// NewCatalog tạo catalog rỗng.
func NewCatalog() *Catalog {
	return &Catalog{byISBN: make(map[string]int)}
}

// Add thêm sách; trả ErrDuplicate khi trùng ISBN.
func (c *Catalog) Add(b Book) error {
	if _, ok := c.byISBN[b.ISBN]; ok {
		return ErrDuplicate
	}
	c.byISBN[b.ISBN] = len(c.books)
	c.books = append(c.books, b)
	return nil
}

// Find tra sách theo ISBN qua chỉ mục.
func (c *Catalog) Find(isbn string) (Book, bool) {
	i, ok := c.byISBN[isbn]
	if !ok {
		return Book{}, false
	}
	return c.books[i], true
}

// Remove xoá sách theo ISBN và dựng lại chỉ mục.
func (c *Catalog) Remove(isbn string) bool {
	i := slices.IndexFunc(c.books, func(b Book) bool { return b.ISBN == isbn })
	if i < 0 {
		return false
	}
	c.books = slices.Delete(c.books, i, i+1)
	// vị trí các sách phía sau đã dịch: dựng lại chỉ mục
	clear(c.byISBN)
	for j, b := range c.books {
		c.byISBN[b.ISBN] = j
	}
	return true
}

// Len trả số đầu sách.
func (c *Catalog) Len() int { return len(c.books) }

// Books trả bản sao danh sách theo thứ tự gốc.
func (c *Catalog) Books() []Book { return slices.Clone(c.books) }

// CountByGenre đếm số đầu sách theo thể loại.
func (c *Catalog) CountByGenre() map[Genre]int {
	counts := make(map[Genre]int)
	for _, b := range c.books {
		counts[b.Genre]++
	}
	return counts
}

// GroupByGenre gom sách theo thể loại.
func (c *Catalog) GroupByGenre() map[Genre][]Book {
	groups := make(map[Genre][]Book)
	for _, b := range c.books {
		// append vào nil slice của khoá mới vẫn chạy đúng
		groups[b.Genre] = append(groups[b.Genre], b)
	}
	return groups
}

// SortedByYear trả bản sao sắp xếp năm giảm dần, cùng năm thì theo tên.
// Thứ tự gốc của catalog không đổi.
func (c *Catalog) SortedByYear() []Book {
	out := slices.Clone(c.books)
	slices.SortFunc(out, func(a, b Book) int {
		return cmp.Or(
			cmp.Compare(b.Year, a.Year),
			cmp.Compare(a.Title, b.Title),
		)
	})
	return out
}

// ByAuthor trả sách của một tác giả; không có kết quả thì trả slice rỗng (không nil).
func (c *Catalog) ByAuthor(name string) []Book {
	out := []Book{}
	for _, b := range c.books {
		if b.Author == name {
			out = append(out, b)
		}
	}
	return out
}
