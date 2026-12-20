package catalog

import (
	"errors"
	"fmt"
)

// Lỗi nghiệp vụ sentinel. MaxLoans (= 3) đã khai báo trong rules.go (Bài 3).
var (
	ErrNotFound     = errors.New("not found")
	ErrNoCopies     = errors.New("no copies available")
	ErrLimitReached = errors.New("loan limit reached")
)

// LoanError mang ngữ cảnh của một thao tác mượn/trả thất bại.
type LoanError struct {
	Op       string // "borrow" hoặc "return"
	MemberID int
	BookID   int
	Err      error // lỗi gốc (đã bọc sentinel bằng %w)
}

func (e *LoanError) Error() string {
	return fmt.Sprintf("%s member=%d book=%d: %v", e.Op, e.MemberID, e.BookID, e.Err)
}

// Unwrap cho errors.Is/As đi xuống lỗi gốc.
func (e *LoanError) Unwrap() error { return e.Err }

// ValidationError mô tả một trường dữ liệu sai (pointer receiver).
type ValidationError struct {
	Field string
	Msg   string
}

func (e *ValidationError) Error() string { return e.Field + ": " + e.Msg }
