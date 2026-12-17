package main

import (
	"fmt"

	"github.com/thaipt-0042/isbn"
)

func main() {
	fmt.Println(isbn.Valid("9786041234567"), isbn.Valid("123"))
}
