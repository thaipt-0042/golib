package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	fmt.Println(7/2, 7%2, 7.0/2) // 3 1 3.5

	title := "Dế Mèn"
	fmt.Println(len(title), utf8.RuneCountInString(title)) // 9 6 (byte vs rune)

	var small int8 = 127
	small++            // tràn số lúc chạy: quay vòng
	fmt.Println(small) // -128

	// Bài 1 (d) — hai lỗi biên dịch đã sửa bằng chuyển kiểu:
	//   var small int8 = 200  -> cannot use 200 (untyped int constant) as int8 value in variable declaration (overflows)
	//   fee := days * rate    -> invalid operation: days * rate (mismatched types int and float64)
	var fixed int16 = 200
	days, rate := 3, 1.5
	fee := float64(days) * rate
	_, _ = fixed, fee
}
