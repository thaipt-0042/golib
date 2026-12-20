// Bài 5: bẫy nil có kiểu.
package main

import (
	"fmt"

	"github.com/thaipt-0042/golib/internal/catalog"
)

// validateBad trả *ValidationError nil qua interface error -> khác nil.
func validateBad(b catalog.Book) error {
	var verr *catalog.ValidationError
	if b.Title == "" {
		verr = &catalog.ValidationError{Field: "Title", Msg: "is empty"}
	}
	return verr
}

// validateOK trả nil tường minh.
func validateOK(b catalog.Book) error {
	if b.Title == "" {
		return &catalog.ValidationError{Field: "Title", Msg: "is empty"}
	}
	return nil
}

func main() {
	valid := catalog.Book{Title: "Go"}
	fmt.Println(validateBad(valid) == nil) // false — dù không có lỗi nào!
	fmt.Println(validateOK(valid) == nil)  // true
}
