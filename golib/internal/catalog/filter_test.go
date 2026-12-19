package catalog

import (
	"slices"
	"testing"
)

func shelfInput() []Book {
	return []Book{
		{Title: "Go", Available: 2},
		{Title: "SQL", Available: 0},
		{Title: "HTTP", Available: 1},
	}
}

// Test chứng minh lỗi: OnShelf không được sửa slice đầu vào.
// Với bản lọc tại chỗ (out := books[:0]) test này FAIL vì books[1] thành "HTTP".
func TestOnShelfKeepsInput(t *testing.T) {
	books := shelfInput()
	backup := slices.Clone(books)
	got := OnShelf(books)
	if len(got) != 2 {
		t.Errorf("len(OnShelf) = %d, want 2", len(got))
	}
	if !slices.Equal(books, backup) {
		t.Errorf("đầu vào bị sửa: books[1] = %q, want %q", books[1].Title, backup[1].Title)
	}
}

// Minh hoạ bản lỗi: đầu vào bị ghi đè đúng như dự đoán.
func TestOnShelfInPlaceAliasing(t *testing.T) {
	books := shelfInput()
	onShelfInPlace(books)
	if books[1].Title != "HTTP" {
		t.Errorf("books[1] = %q; bản lọc tại chỗ đáng lẽ ghi đè thành HTTP", books[1].Title)
	}
}

// append trên slice con: s[:n:n] giới hạn cap nên append phải cấp phát mảng mới.
func TestAppendFullSliceExpression(t *testing.T) {
	books := shelfInput()
	head := books[:1]
	_ = append(head, Book{Title: "Rust"}) // cap còn chỗ: ghi đè books[1]!
	if books[1].Title != "Rust" {
		t.Fatalf("không có full slice expression, append đáng lẽ ghi vào books[1]")
	}

	books = shelfInput()
	safe := books[:1:1] // len 1, cap 1
	safe = append(safe, Book{Title: "Rust"})
	if books[1].Title != "SQL" || safe[1].Title != "Rust" {
		t.Errorf("books[1] = %q, safe[1] = %q; want SQL, Rust", books[1].Title, safe[1].Title)
	}
}
