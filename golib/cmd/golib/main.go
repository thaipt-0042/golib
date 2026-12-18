package main

import (
	"fmt"

	"github.com/thaipt-0042/golib/internal/catalog"
)

func main() {
	// Bài 1 (b): hằng và iota
	fmt.Println(catalog.Fiction, catalog.Tech)      // 0 3
	fmt.Println(catalog.MaxLoans, catalog.LoanDays) // 3 14

	// Bài 2 (d): hàm tính phí
	fmt.Println(catalog.TotalFine())              // 0
	fmt.Println(catalog.TotalFine(5_000, 15_000)) // 20000
	fmt.Println(catalog.FeeInfo(25))              // 100000 true

	// Bài 3 (c): closure sinh ID — hai bộ sinh có biến next riêng
	nextID := catalog.NewIDGen(1)
	fmt.Println(nextID(), nextID(), nextID()) // 1 2 3
	other := catalog.NewIDGen(100)
	fmt.Println(other(), nextID()) // 100 4

	// Bài 3 (c): mượn/trả qua con trỏ
	avail := 1
	fmt.Println(catalog.Borrow(&avail), avail) // true 0
	fmt.Println(catalog.Borrow(&avail), avail) // false 0
	catalog.Return(&avail, 1)
	catalog.Return(&avail, 1)
	fmt.Println(avail) // 1 (không vượt copies)

	// Bài 3 (e): phiên bản truyền tham trị không sửa được avail của main
	catalog.BorrowByValue(avail)
	fmt.Println("sau BorrowByValue:", avail) // vẫn 1
}
