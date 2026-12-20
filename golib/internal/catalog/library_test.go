package catalog

import (
	"errors"
	"fmt"
	"testing"
)

func newTestLibrary() *Library {
	return NewLibrary(
		&Book{ID: 1, Title: "Clean Code", Copies: 1, Available: 0},
		&Book{ID: 2, Title: "Go in Action", Copies: 9, Available: 9},
	)
}

func TestBorrowErrors(t *testing.T) {
	lib := newTestLibrary()
	for range MaxLoans { // bạn đọc 7 mượn đủ 3 cuốn
		if err := lib.Borrow(2, 7); err != nil {
			t.Fatal(err)
		}
	}
	tests := []struct {
		name           string
		member, bookID int
		want           error
	}{
		{"không có sách", 1, 99, ErrNotFound},
		{"hết bản", 1, 1, ErrNoCopies},
		{"quá giới hạn", 7, 2, ErrLimitReached},
		{"hợp lệ", 1, 2, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := lib.Borrow(tc.bookID, tc.member)
			if !errors.Is(err, tc.want) {
				t.Errorf("Borrow() = %v, want %v", err, tc.want)
			}
		})
	}
}

// Một lỗi đã bọc 2 lớp vẫn phân loại được bằng cả errors.Is lẫn errors.AsType.
func TestLoanErrorTwoLayers(t *testing.T) {
	lib := newTestLibrary()
	err := fmt.Errorf("cli: %w", lib.Borrow(1, 5)) // lớp 1: LoanError, lớp 2: cli
	if !errors.Is(err, ErrNoCopies) {
		t.Errorf("errors.Is(err, ErrNoCopies) = false; err = %v", err)
	}
	le, ok := errors.AsType[*LoanError](err)
	if !ok {
		t.Fatalf("errors.AsType[*LoanError] không tìm thấy; err = %v", err)
	}
	if le.BookID != 1 || le.Op != "borrow" || le.MemberID != 5 {
		t.Errorf("LoanError = %+v, want Op=borrow BookID=1 MemberID=5", le)
	}
}

func TestReturnNotFound(t *testing.T) {
	err := fmt.Errorf("cli: %w", newTestLibrary().Return(42, 9))
	if got := err.Error(); got != "cli: return member=9 book=42: book 42: not found" {
		t.Errorf("err = %q", got)
	}
	if le, ok := errors.AsType[*LoanError](err); !ok || le.Op != "return" || le.BookID != 42 {
		t.Errorf("AsType = %+v, %t", le, ok)
	}
}

func TestBorrowThenReturn(t *testing.T) {
	b := &Book{ID: 3, Title: "Go", Copies: 1, Available: 1}
	lib := NewLibrary(b)
	if err := lib.Borrow(3, 1); err != nil || b.Available != 0 {
		t.Fatalf("Borrow = %v, Available = %d", err, b.Available)
	}
	if err := lib.Return(3, 1); err != nil || b.Available != 1 {
		t.Fatalf("Return = %v, Available = %d", err, b.Available)
	}
}
