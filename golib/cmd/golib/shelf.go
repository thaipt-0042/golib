package main

import "github.com/thaipt-0042/golib/internal/catalog"

// Shelf là kệ sách. Map là generic method (cần go >= 1.27 trong go.mod).
type Shelf []catalog.Book

// Map biến mỗi sách thành T.
func (s Shelf) Map[T any](f func(catalog.Book) T) []T {
	out := make([]T, 0, len(s))
	for _, b := range s {
		out = append(out, f(b))
	}
	return out
}

// Filter là method thường.
func (s Shelf) Filter(keep func(catalog.Book) bool) Shelf {
	var out Shelf
	for _, b := range s {
		if keep(b) {
			out = append(out, b)
		}
	}
	return out
}
