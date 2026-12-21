package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/thaipt-0042/golib/internal/catalog"
	"github.com/thaipt-0042/golib/internal/store"
)

const dataDir = "data"

// app giữ trạng thái CLI: catalog nạp từ data/books.csv vào MemoryStore (Bài 7).
type app struct {
	path string
	st   *store.MemoryStore
	lib  *catalog.Library // quy tắc mượn/trả (Bài 8)
}

// loadApp nạp catalog; file chưa có thì bắt đầu với catalog rỗng.
func loadApp(path string) (*app, error) {
	books, err := store.LoadFile(path)
	if err != nil {
		return nil, err
	}
	a := &app{path: path, st: store.NewMemoryStore(), lib: catalog.NewLibrary()}
	for _, b := range books {
		a.st.Add(b)
	}
	a.syncLibrary()
	return a, nil
}

// syncLibrary đưa sách trong kho sang Library (giữ bộ đếm mượn của Library).
func (a *app) syncLibrary() {
	for _, b := range a.st.List() {
		if p := a.lib.Book(b.ID); p != nil {
			*p = b
			continue
		}
		bb := b
		a.lib.Add(&bb)
	}
}

// save ghi catalog ra data/books.csv (ghi nguyên tử).
func (a *app) save() error {
	if err := os.MkdirAll(filepath.Dir(a.path), 0o755); err != nil {
		return err
	}
	return store.SaveFile(a.path, a.st.List())
}

func (a *app) list() {
	books := a.st.List()
	if len(books) == 0 {
		fmt.Println("(catalog rỗng)")
	}
	for i, b := range books {
		fmt.Printf("%d. %s [id=%d] còn %d/%d\n", i+1, b.Title, b.ID, b.Available, b.Copies)
	}
}

// add <isbn> <copies> <tên sách...>
func (a *app) add(args []string) {
	if len(args) < 3 {
		fmt.Println("cú pháp: add <isbn> <số bản> <tên sách>")
		return
	}
	copies, err := strconv.Atoi(args[1])
	if err != nil || copies < 1 {
		fmt.Println("số bản phải là số nguyên >= 1")
		return
	}
	b := catalog.Book{ISBN: args[0], Title: strings.Join(args[2:], " "), Copies: copies, Available: copies}
	id := a.st.Add(b)
	a.syncLibrary()
	fmt.Printf("đã thêm #%d %s\n", id, b.Title)
}

// report ghi data/report.txt, mỗi sách một dòng.
func (a *app) report() {
	path := filepath.Join(dataDir, "report.txt")
	if err := store.WriteReport(path, a.st.List()); err != nil {
		fmt.Println("lỗi ghi báo cáo:", err)
		return
	}
	fmt.Println("đã ghi", path)
}

// importCmd nhập từ file/thư mục bên trong data/ (qua os.Root).
func (a *app) importCmd(name string) error {
	res, err := store.ImportFromRoot(dataDir, name)
	if err != nil {
		return err
	}
	store.MergeBooks(a.st, res.Books)
	a.syncLibrary()
	fmt.Printf("đã nhập %d sách từ %d file\n", len(res.Books), len(res.Files))
	return nil
}

// loan mượn/trả theo bookID qua Library rồi ghi lại vào kho.
func (a *app) loan(cmd string, bookID, memberID int) {
	var err error
	if cmd == "borrow" {
		err = a.lib.Borrow(bookID, memberID)
	} else {
		err = a.lib.Return(bookID, memberID)
	}
	if err == nil {
		a.st.Update(*a.lib.Book(bookID))
		fmt.Printf("%s ok: book=%d member=%d\n", cmd, bookID, memberID)
		return
	}
	err = fmt.Errorf("cli: %w", err)
	switch {
	case errors.Is(err, catalog.ErrNotFound):
		fmt.Println("Không tìm thấy sách")
	case errors.Is(err, catalog.ErrNoCopies):
		fmt.Println("Không thể mượn: sách đã hết bản")
	case errors.Is(err, catalog.ErrLimitReached):
		fmt.Printf("Không thể mượn: bạn đọc đã mượn đủ %d cuốn\n", catalog.MaxLoans)
	default:
		fmt.Println("Lỗi hệ thống:", err)
	}
	if le, ok := errors.AsType[*catalog.LoanError](err); ok {
		fmt.Printf("thao tác %s sách %d thất bại (%v)\n", le.Op, le.BookID, err)
	}
}
