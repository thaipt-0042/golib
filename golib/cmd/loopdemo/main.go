package main

import "fmt"

// Bài 4 (d): Go 1.22+ tạo biến i mới cho mỗi lần lặp.
func main() {
	var printers []func()
	for i := range 3 {
		printers = append(printers, func() { fmt.Print(i, " ") })
	}
	for _, p := range printers {
		p()
	}
	fmt.Println() // in: 0 1 2
}
