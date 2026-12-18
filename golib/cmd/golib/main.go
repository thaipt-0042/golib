package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/thaipt-0042/golib/internal/catalog"
	"github.com/thaipt-0042/golib/internal/store"
)

func main() {
	fmt.Println("GoLib v0.1")
	books := []catalog.Book{
		{ISBN: "9786041000001", Title: "Dế Mèn phiêu lưu ký", Year: 1941, Copies: 2, Available: 2},
		{ISBN: "9786041000002", Title: "Số Đỏ", Year: 1936, Copies: 1, Available: 0},
		{ISBN: "9786041000003", Title: "Tắt đèn", Year: 1939, Copies: 3, Available: 1},
	}

	// Bài 2: kho generic theo khoá ISBN và theo ID bạn đọc
	bookRepo := store.NewRepo[string, catalog.Book]()
	for _, b := range books {
		bookRepo.Put(b.ISBN, b)
	}
	memberRepo := store.NewRepo[int, catalog.Member]()
	memberRepo.Put(1, catalog.Member{ID: 1, Name: "An"})
	memberRepo.Put(2, catalog.Member{ID: 2, Name: "Bình"})

	sc := bufio.NewScanner(os.Stdin)
loop:
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) == 0 {
			continue // dòng trống: bỏ qua
		}
		switch cmd := fields[0]; cmd {
		case "list":
			// Bài 3: dùng iterator Indexed
			for n, title := range catalog.Indexed(books) {
				b := books[n-1]
				fmt.Printf("%d. %s [%s] còn %d/%d\n", n, title, b.ISBN, b.Available, b.Copies)
			}
		case "shelf":
			for b := range catalog.OnShelf(books) {
				fmt.Printf("%s (còn %d)\n", b.Title, b.Available)
			}
		case "borrow", "return":
			if len(fields) < 2 {
				fmt.Println("thiếu ISBN")
				break // chỉ thoát switch, vòng for vẫn chạy
			}
			i := findISBN(books, fields[1])
			if i < 0 {
				fmt.Println("không tìm thấy:", fields[1])
				break
			}
			b := &books[i] // con trỏ tới phần tử để sửa trực tiếp
			if cmd == "borrow" {
				if b.Available == 0 {
					fmt.Println("hết sách:", b.Title)
					break
				}
				b.Available--
				fmt.Println("đã mượn:", b.Title)
			} else {
				b.Available = min(b.Available+1, b.Copies)
				fmt.Println("đã trả:", b.Title)
			}
		case "titles":
			// Bài 1: Filter + Map
			onShelf := catalog.Filter(books, func(b catalog.Book) bool { return b.Available > 0 })
			fmt.Println(catalog.Map(onShelf, func(b catalog.Book) string { return b.Title }))
		case "newest":
			years := catalog.Map(books, func(b catalog.Book) int { return b.Year })
			if y, ok := catalog.MaxOf(years); ok {
				fmt.Println("năm xuất bản mới nhất:", y)
			}
		case "repo":
			if b, ok := bookRepo.Get("9786041000003"); ok {
				fmt.Println(b.Title, ok, bookRepo.Len(), memberRepo.Len())
			}
		case "fees":
			for d := range 26 {
				if d%5 != 0 {
					continue
				}
				fmt.Printf("%d ngày: %d đ\n", d, catalog.LateFee(d))
			}
		case "quit":
			break loop // thoát hẳn vòng for
		default:
			fmt.Printf("lệnh không hợp lệ: %q\n", cmd)
		}
	}
	if err := sc.Err(); err != nil { // nil nếu chỉ là EOF
		fmt.Fprintln(os.Stderr, "lỗi đọc:", err)
		os.Exit(1)
	}
	fmt.Println("tạm biệt")
}

// findISBN trả vị trí sách có ISBN tương ứng, -1 nếu không có.
func findISBN(books []catalog.Book, isbn string) int {
	for i, b := range books {
		if b.ISBN == isbn {
			return i
		}
	}
	return -1
}
