package main

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/thaipt-0042/golib/internal/catalog"
	"github.com/thaipt-0042/golib/internal/remind"
	"github.com/thaipt-0042/golib/internal/store"
)

const dataDir = "data"

// app giữ trạng thái CLI: catalog nạp từ data/books.csv vào MemoryStore (Bài 7),
// phiếu mượn nạp từ data/loans.csv vào Library (Bài 8, 11).
type app struct {
	path      string
	loansPath string
	st        *store.MemoryStore
	lib       *catalog.Library
}

// loadApp nạp catalog; file chưa có thì bắt đầu với catalog rỗng.
func loadApp(path string) (*app, error) {
	books, err := store.LoadFile(path)
	if err != nil {
		return nil, err
	}
	a := &app{path: path, loansPath: filepath.Join(filepath.Dir(path), "loans.csv"),
		st: store.NewMemoryStore(), lib: catalog.NewLibrary()}
	for _, b := range books {
		a.st.Add(b)
	}
	a.syncLibrary()
	loans, err := store.LoadLoans(a.loansPath)
	if err != nil {
		return nil, err
	}
	a.lib.LoadLoans(loans)
	return a, nil
}

// syncLibrary đưa sách trong kho sang Library (giữ bộ đếm mượn của Library).
func (a *app) syncLibrary() {
	for _, b := range a.st.List() {
		a.lib.SetBook(b)
	}
}

// save ghi catalog ra data/books.csv (ghi nguyên tử).
func (a *app) save() error {
	if err := os.MkdirAll(filepath.Dir(a.path), 0o755); err != nil {
		return err
	}
	if err := store.SaveFile(a.path, a.st.List()); err != nil {
		return err
	}
	return store.SaveLoans(a.loansPath, a.lib.Loans())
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

// loan mượn/trả theo bookID tại thời điểm at, in phiếu với ngày 02/01/2006 và giờ 15:04.
func (a *app) loan(cmd string, bookID, memberID int, at time.Time) {
	var (
		ln  catalog.Loan
		err error
	)
	if cmd == "borrow" {
		ln, err = a.lib.BorrowAt(bookID, memberID, at)
	} else {
		ln, err = a.lib.ReturnAt(bookID, memberID, at)
	}
	if err == nil {
		b, _ := a.lib.Book(bookID)
		a.st.Update(b)
		switch {
		case cmd == "borrow":
			fmt.Printf("phiếu #%d: %s — mượn %s lúc %s, hạn trả %s (book=%d member=%d)\n",
				ln.ID, b.Title, ln.BorrowedAt.In(catalog.VN).Format("02/01/2006"),
				ln.BorrowedAt.In(catalog.VN).Format("15:04"), ln.DueAt.In(catalog.VN).Format("02/01/2006"), bookID, memberID)
		case ln.ID != 0:
			days := catalog.LateDays(ln.DueAt, at)
			fmt.Printf("trả phiếu #%d (%s) ngày %s: trễ %d ngày, phí %d đ\n",
				ln.ID, b.Title, at.In(catalog.VN).Format("02/01/2006"), days, catalog.ReturnFee(ln.DueAt, at))
		default:
			fmt.Printf("đã trả: %s (không có phiếu mở của bạn đọc %d)\n", b.Title, memberID)
		}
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

// overdue liệt kê phiếu chưa trả đã quá hạn tính đến now.
func (a *app) overdue(now time.Time) {
	list := a.lib.Overdue(now)
	if len(list) == 0 {
		fmt.Println("không có phiếu quá hạn")
	}
	for _, ln := range list {
		days := catalog.LateDays(ln.DueAt, now)
		fmt.Printf("phiếu #%d: %s, bạn đọc %d, hạn %s, trễ %d ngày, phí tạm tính %d đ\n",
			ln.ID, a.lib.Title(ln.BookID), ln.MemberID, ln.DueAt.In(catalog.VN).Format("02/01/2006"),
			days, catalog.LateFee(days))
	}
}

// remindCheck (Bài 3): log các phiếu chưa trả có hạn trong 48 giờ tới.
func (a *app) remindCheck(now time.Time) {
	for _, ln := range a.lib.Loans() {
		if !ln.IsReturned() && remind.DueSoon(ln.DueAt, now, 48*time.Hour) {
			slog.Info("sắp đến hạn", "loan", ln.ID, "book", a.lib.Title(ln.BookID),
				"member", ln.MemberID, "due", ln.DueAt.In(catalog.VN).Format("02/01/2006 15:04"))
		}
	}
}
