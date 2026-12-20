package main

import (
	"fmt"

	"github.com/thaipt-0042/golib/internal/catalog"
)

// demo in phần kiểm chứng của Bài 7 trước khi vào menu.
func demo() {
	// Bài 1: method value/pointer receiver
	b := catalog.Book{ID: 1, Title: "Go", Year: 2015, Genre: catalog.Tech, Copies: 2, Available: 2}
	fmt.Println(b.Borrow(), b.Borrow(), b.Borrow()) // true true false
	fmt.Println(b)                                  // #1 Go (2015) [Tech] 0/2
	fmt.Println(catalog.Genre(9))                   // Genre(9)

	// Bài 3: type switch và embedding
	eb := catalog.EBook{
		Book:       catalog.Book{Title: "Learning Go", Year: 2024, Copies: 1, Available: 1},
		FileSizeMB: 12,
	}
	for _, v := range []any{42, "Go", catalog.Tech, 3.14, nil, eb} {
		fmt.Println(catalog.Describe(v))
	}
	before := eb.Available
	eb.Borrow() // = (&eb.Book).Borrow()
	fmt.Println("Available:", before, "->", eb.Available)

	// Bài 5: generic method Map trên Shelf
	shelf := Shelf{
		{Title: "Go", Year: 2015, Genre: catalog.Tech, Copies: 1, Available: 1},
		{Title: "Rust", Year: 2018, Genre: catalog.Tech, Copies: 2, Available: 2},
		{Title: "Clean Code", Year: 2008, Genre: catalog.Tech, Copies: 1, Available: 0},
		{Title: "Dế Mèn phiêu lưu ký", Year: 1941, Genre: catalog.Fiction, Copies: 2, Available: 2},
	}
	tech := shelf.Filter(func(b catalog.Book) bool { return b.Genre == catalog.Tech && b.IsAvailable() })
	titles := tech.Map(func(b catalog.Book) string { return b.Title })
	years := tech.Map(func(b catalog.Book) int { return b.Year })
	fmt.Println(titles, years) // [Go Rust] [2015 2018]
}
