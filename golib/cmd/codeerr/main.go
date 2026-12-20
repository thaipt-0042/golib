// Bài 5: bẫy bọc *E khi Error() dùng value receiver.
package main

import (
	"errors"
	"fmt"
)

// CodeError cài Error() bằng VALUE receiver: kiểu thoả error là CodeError.
type CodeError struct{ Code int }

func (e CodeError) Error() string { return fmt.Sprintf("code %d", e.Code) }

func main() {
	var ce CodeError

	// SAI: trong cây lỗi là *CodeError nên errors.As(&ce) với ce CodeError không khớp.
	// Bước (d): bỏ error(...) để viết thẳng fmt.Errorf("import: %w", &CodeError{Code: 422})
	// rồi chạy go vet ./... — vet sẽ báo:
	//   %w wants operand of error type CodeError, not pointer type *CodeError (defeats errors.Is)
	err := fmt.Errorf("import: %w", error(&CodeError{Code: 422}))
	fmt.Println(errors.As(err, &ce)) // false

	// ĐÚNG: bọc giá trị CodeError
	err = fmt.Errorf("import: %w", CodeError{Code: 422})
	fmt.Println(errors.As(err, &ce), ce.Code) // true 422
}
