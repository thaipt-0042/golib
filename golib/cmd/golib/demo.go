package main

import (
	"errors"
	"fmt"

	"github.com/thaipt-0042/golib/internal/catalog"
)

// demo in phần kiểm chứng của Bài 8 trước khi vào menu.
func demo() {
	// Bài 2: Validate + errors.Join + errors.AsType
	bad := catalog.Book{ISBN: "123", Copies: 1, Available: 2}
	err := bad.Validate()
	fmt.Println(err)
	if ve, ok := errors.AsType[*catalog.ValidationError](err); ok {
		fmt.Println("trường sai đầu tiên:", ve.Field) // ISBN
	}
	good := catalog.Book{ISBN: "9786041234567", Title: "Go", Copies: 1, Available: 1}
	fmt.Println(good.Validate() == nil) // true

	// Bài 3: nhập dữ liệu, một dòng hỏng không làm sập chương trình
	lines := []string{"9786041234567;Go", "bad-line", "9786049876543;Rust"}
	var errs []error
	okCount := 0
	for _, line := range lines {
		if _, err := safeParse(line); err != nil {
			errs = append(errs, err)
			continue
		}
		okCount++
	}
	fmt.Printf("nhập %d/%d dòng, %d lỗi\n", okCount, len(lines), len(errs))
	for _, e := range errs {
		fmt.Println(" -", e)
	}
}
