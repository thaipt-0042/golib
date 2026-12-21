package main

import (
	"bufio"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/thaipt-0042/golib/internal/catalog"
)

func main() {
	// Lệnh dòng lệnh một lần (Bài 9): import / channels / pipeline
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "import":
			runImport(os.Args[2:])
			return
		case "channels":
			runChannels()
			return
		case "pipeline":
			runPipeline()
			return
		case "demo":
			demo() // phần kiểm chứng của Bài 8
			return
		}
	}
	fmt.Println("GoLib v0.1")
	books := catalog.SampleBooks()
	ptrs := make([]*catalog.Book, len(books))
	for i := range books {
		ptrs[i] = &books[i] // Library sửa trực tiếp phần tử trong books
	}
	lib := catalog.NewLibrary(ptrs...)

	sc := bufio.NewScanner(os.Stdin)
loop:
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) == 0 {
			continue
		}
		switch cmd := fields[0]; cmd {
		case "list":
			for n, title := range catalog.Indexed(books) {
				b := books[n-1]
				fmt.Printf("%d. %s [id=%d] còn %d/%d\n", n, title, b.ID, b.Available, b.Copies)
			}
		case "shelf":
			for b := range catalog.OnShelfSeq(books) {
				fmt.Printf("%s (còn %d)\n", b.Title, b.Available)
			}
		case "borrow", "return":
			// borrow <bookID> [memberID] — memberID mặc định là 1
			if len(fields) < 2 {
				fmt.Println("cú pháp:", cmd, "<bookID> [memberID]")
				break
			}
			bookID, err1 := strconv.Atoi(fields[1])
			memberID, err2 := 1, error(nil)
			if len(fields) > 2 {
				memberID, err2 = strconv.Atoi(fields[2])
			}
			if err := errors.Join(err1, err2); err != nil {
				fmt.Println("ID không hợp lệ:", err)
				break
			}
			handleLoan(lib, cmd, bookID, memberID)
		case "report":
			c := catalog.NewCatalog()
			for _, b := range books {
				_ = c.Add(b)
			}
			counts := c.CountByGenre()
			for _, g := range slices.Sorted(maps.Keys(counts)) {
				fmt.Printf("%v: %d\n", g, counts[g])
			}
		case "fees":
			for d := range 26 {
				if d%5 != 0 {
					continue
				}
				fmt.Printf("%d ngày: %d đ\n", d, catalog.LateFee(d))
			}
		case "quit":
			break loop
		default:
			fmt.Printf("lệnh không hợp lệ: %q\n", cmd)
		}
	}
	if err := sc.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "lỗi đọc:", err)
		os.Exit(1)
	}
	fmt.Println("tạm biệt")
}

// handleLoan gọi Library và ánh xạ lỗi sang thông báo tiếng Việt.
func handleLoan(lib *catalog.Library, cmd string, bookID, memberID int) {
	var err error
	if cmd == "borrow" {
		err = lib.Borrow(bookID, memberID)
	} else {
		err = lib.Return(bookID, memberID)
	}
	if err == nil {
		if cmd == "borrow" {
			fmt.Printf("đã mượn: book=%d member=%d\n", bookID, memberID)
		} else {
			fmt.Printf("đã trả: book=%d member=%d\n", bookID, memberID)
		}
		return
	}
	err = fmt.Errorf("cli: %w", err) // bọc thêm một lớp

	// Bài 1: phân loại bằng errors.Is (sau này ánh xạ sang mã HTTP)
	switch {
	case errors.Is(err, catalog.ErrNotFound):
		fmt.Println("Không tìm thấy sách") // HTTP 404
	case errors.Is(err, catalog.ErrNoCopies):
		fmt.Println("Không thể mượn: sách đã hết bản") // HTTP 409
	case errors.Is(err, catalog.ErrLimitReached):
		fmt.Printf("Không thể mượn: bạn đọc đã mượn đủ %d cuốn\n", catalog.MaxLoans) // HTTP 409
	default:
		fmt.Println("Lỗi hệ thống:", err) // HTTP 500
	}
	// Bài 4: lấy ngữ cảnh bằng errors.AsType
	if le, ok := errors.AsType[*catalog.LoanError](err); ok {
		fmt.Printf("thao tác %s sách %d thất bại (%v)\n", le.Op, le.BookID, err)
	}
}
