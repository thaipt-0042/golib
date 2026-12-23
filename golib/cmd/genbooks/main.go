// Lệnh genbooks sinh file JSON lớn để thử POST /books/import.
//
//	go run ./cmd/genbooks -n 100000 -o books_100k.json
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/thaipt-0042/golib/internal/catalog"
)

func main() {
	n := flag.Int("n", 100_000, "số sách")
	out := flag.String("o", "books_100k.json", "file kết quả")
	flag.Parse()
	f, err := os.Create(*out)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	w := bufio.NewWriter(f)
	enc := json.NewEncoder(w)
	w.WriteString("[")
	for i := range *n {
		if i > 0 {
			w.WriteString(",")
		}
		enc.Encode(catalog.Book{ISBN: fmt.Sprintf("979%010d", i), Title: fmt.Sprintf("Sách %d", i),
			Year: 2000 + i%25, Genre: catalog.Genre(i % 4), Copies: 1 + i%3})
	}
	w.WriteString("]\n")
	if err := w.Flush(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := f.Close(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("đã ghi %d sách vào %s\n", *n, *out)
}
