package main

import (
	crand "crypto/rand"
	"fmt"
	"math/rand/v2"

	"github.com/thaipt-0042/golib/internal/catalog"
)

var version = initVersion()

func initVersion() string {
	fmt.Println("main: khởi tạo biến version")
	return "v0.2"
}

func init() {
	fmt.Println("main: init")
}

func main() {
	fmt.Println("main: GoLib", version)
	catalog.Add("Go cơ bản")
	catalog.Add("Cấu trúc dữ liệu")
	fmt.Printf("Số đầu sách: %d – tối đa mượn: %d\n", catalog.Count(), catalog.MaxLoans)

	// Hai package cùng tên "rand" -> dùng alias crand cho crypto/rand.
	fmt.Println("math/rand/v2 IntN(100):", rand.IntN(100))
	fmt.Println("len(crand.Text()):", len(crand.Text()))
}
