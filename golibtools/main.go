package main

import (
	"fmt"

	// Cố ý import package internal của module khác để xem lỗi.
	"github.com/thaipt-0042/golib/internal/catalog"
)

func main() {
	fmt.Println("Số đầu sách:", catalog.Count())
}
