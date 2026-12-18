package main

import (
	"fmt"
	"os"

	"github.com/thaipt-0042/golib/internal/catalog"
)

func newCounter() *int {
	n := 10
	return &n // an toàn: n được chuyển lên heap (moved to heap: n)
}

func main() {
	c := newCounter()
	*c++
	fmt.Println("counter:", *c) // 11

	// Bài 5 (d): Go 1.26+ new nhận biểu thức
	fee := new(catalog.LateFee(3)) // *int, *fee == 15000
	*fee += 5_000
	fmt.Println(*fee) // 20000

	// Bài 5 (c): chạy `go run ./cmd/ptrdemo nil` để thấy panic
	if len(os.Args) > 1 && os.Args[1] == "nil" {
		var p *int
		fmt.Println(*p) // panic: nil pointer dereference
	}
}
