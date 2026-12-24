package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/thaipt-0042/golib/internal/catalog"
)

// testDB mở DB test (GOLIB_TEST_DATABASE_URL), Migrate rồi TRUNCATE sạch dữ liệu.
// Chưa đặt biến môi trường thì test bị SKIP.
func testDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("GOLIB_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("chưa đặt GOLIB_TEST_DATABASE_URL")
	}
	ctx := context.Background()
	db, err := OpenDB(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `TRUNCATE loans, books, members RESTART IDENTITY CASCADE`); err != nil {
		t.Fatal(err)
	}
	return db
}

func addMembers(t *testing.T, db *sql.DB, n int) {
	t.Helper()
	for i := 1; i <= n; i++ {
		if _, err := db.Exec(`INSERT INTO members (name, email) VALUES ($1, $2)`,
			fmt.Sprintf("Bạn đọc %d", i), fmt.Sprintf("m%d@golib.example", i)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestPGCRUD(t *testing.T) {
	db := testDB(t)
	s := NewPGStore(db)
	ctx := context.Background()

	b, err := s.AddBook(ctx, catalog.Book{ISBN: "9780134190440", Title: "The Go Programming Language",
		Author: "Donovan, Kernighan", Year: 2015, Genre: catalog.Tech, Copies: 2})
	if err != nil || b.ID != 1 || b.Available != 2 {
		t.Fatalf("AddBook = %+v, %v", b, err)
	}
	if _, err := s.AddBook(ctx, catalog.Book{ISBN: "9780134190440", Title: "x", Copies: 1}); !errors.Is(err, catalog.ErrDuplicate) {
		t.Fatalf("AddBook trùng = %v, want ErrDuplicate", err)
	}
	got, err := s.GetBook(ctx, 1)
	if err != nil || got != b {
		t.Fatalf("GetBook = %+v, %v; want %+v", got, err, b)
	}
	if _, err := s.GetBook(ctx, 99); !errors.Is(err, catalog.ErrNotFound) {
		t.Fatalf("GetBook(99) = %v", err)
	}
	// Lần insert trùng ở trên vẫn tiêu một giá trị IDENTITY nên ID mới là 3, không phải 2.
	v, _ := s.AddBook(ctx, catalog.Book{ISBN: "9786041000002", Title: "Vũ trụ", Copies: 1}) // year NULL
	list, err := s.ListBooks(ctx)
	if err != nil || len(list) != 2 || list[1].Year != 0 {
		t.Fatalf("ListBooks = %+v, %v", list, err)
	}
	if y, err := s.BookYear(ctx, v.ID); err != nil || y.Valid {
		t.Errorf("BookYear = %+v, %v; want NULL", y, err)
	}
	if err := s.DeleteBook(ctx, v.ID); err != nil {
		t.Errorf("DeleteBook = %v", err)
	}
	if err := s.DeleteBook(ctx, v.ID); !errors.Is(err, catalog.ErrNotFound) {
		t.Errorf("DeleteBook lần 2 = %v", err)
	}
}

func TestPGBorrowRules(t *testing.T) {
	db := testDB(t)
	s := NewPGStore(db)
	ctx := context.Background()
	addMembers(t, db, 1)
	for i, copies := range []int{1, 1, 1, 1, 0} {
		s.AddBook(ctx, catalog.Book{ISBN: fmt.Sprintf("97800000000%02d", i), Title: fmt.Sprint("B", i), Copies: copies})
	}
	l, err := s.Borrow(ctx, 1, 1)
	if err != nil || l.ID != 1 || !l.DueAt.Equal(l.BorrowedAt.AddDate(0, 0, 14)) {
		t.Fatalf("Borrow = %+v, %v", l, err)
	}
	if _, err := s.Borrow(ctx, 1, 1); !errors.Is(err, catalog.ErrNoCopies) {
		t.Errorf("hết bản: %v", err)
	}
	if _, err := s.Borrow(ctx, 99, 1); !errors.Is(err, catalog.ErrNotFound) {
		t.Errorf("sách 99: %v", err)
	}
	s.Borrow(ctx, 2, 1)
	s.Borrow(ctx, 3, 1)
	if _, err := s.Borrow(ctx, 4, 1); !errors.Is(err, catalog.ErrLimitReached) {
		t.Errorf("cuốn thứ 4: %v", err)
	}
	if b, _ := s.GetBook(ctx, 4); b.Available != 1 {
		t.Errorf("available của cuốn thứ 4 = %d, want 1 (không đổi)", b.Available)
	}
	var n int
	db.QueryRow(`SELECT count(*) FROM loans`).Scan(&n)
	if n != 3 {
		t.Errorf("loans = %d, want 3", n)
	}
}

// 10 bạn đọc tranh nhau 1 sách 3 bản: đúng 3 phiếu thành công.
func TestConcurrentBorrow(t *testing.T) {
	db := testDB(t)
	s := NewPGStore(db)
	ctx := context.Background()
	addMembers(t, db, 10)
	s.AddBook(ctx, catalog.Book{ISBN: "9780000000001", Title: "Hot", Copies: 3})

	var wg sync.WaitGroup
	var mu sync.Mutex
	ok := 0
	for m := 1; m <= 10; m++ {
		wg.Go(func() {
			_, err := s.Borrow(ctx, 1, m)
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				ok++
			} else if !errors.Is(err, catalog.ErrNoCopies) {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	b, _ := s.GetBook(ctx, 1)
	if ok != 3 || b.Available != 0 {
		t.Fatalf("ok=%d available=%d, want 3 và 0", ok, b.Available)
	}
}

// 1 bạn đọc mượn đồng thời 6 sách khác nhau: chỉ đúng MaxLoans (3) phiếu thành công.
// Thiếu FOR UPDATE trên dòng members thì các transaction cùng đếm thấy < 3 -> vượt giới hạn.
func TestConcurrentSameMember(t *testing.T) {
	db := testDB(t)
	s := NewPGStore(db)
	ctx := context.Background()
	addMembers(t, db, 1)
	for i := range 6 {
		s.AddBook(ctx, catalog.Book{ISBN: fmt.Sprintf("97800000001%02d", i), Title: fmt.Sprint("S", i), Copies: 1})
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	ok := 0
	for book := 1; book <= 6; book++ {
		wg.Go(func() {
			_, err := s.Borrow(ctx, book, 1)
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				ok++
			} else if !errors.Is(err, catalog.ErrLimitReached) {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if ok != catalog.MaxLoans {
		t.Fatalf("số phiếu thành công = %d, want %d", ok, catalog.MaxLoans)
	}
}

func TestMigrateTwice(t *testing.T) {
	db := testDB(t) // đã Migrate một lần
	if err := Migrate(context.Background(), db); err != nil {
		t.Fatalf("Migrate lần 2: %v", err)
	}
	rows, err := db.Query(`SELECT version FROM schema_migrations ORDER BY version`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var vs []int
	for rows.Next() {
		var v int
		rows.Scan(&v)
		vs = append(vs, v)
	}
	if fmt.Sprint(vs) != "[1 2]" {
		t.Errorf("versions = %v, want [1 2]", vs)
	}
}

func TestImportBooksDuplicate(t *testing.T) {
	db := testDB(t)
	s := NewPGStore(db)
	ctx := context.Background()
	books := []catalog.Book{
		{ISBN: "9781000000001", Title: "A", Copies: 1},
		{ISBN: "9781000000002", Title: "B", Copies: 1, Year: 2020},
		{ISBN: "9781000000001", Title: "A trùng", Copies: 1}, // phần tử thứ 3 (chỉ số 2)
	}
	err := s.ImportBooks(ctx, books)
	if err == nil || !strings.Contains(err.Error(), "sách thứ 2") || !strings.Contains(err.Error(), "SQLSTATE 23505") {
		t.Fatalf("err = %v", err)
	}
	t.Logf("lỗi: %v", err)
	var n int
	db.QueryRow(`SELECT count(*) FROM books`).Scan(&n)
	if n != 0 {
		t.Fatalf("books = %d, want 0 (rollback toàn bộ)", n)
	}
	if err := s.ImportBooks(ctx, books[:2]); err != nil {
		t.Fatal(err)
	}
	if list, _ := s.ListBooks(ctx); len(list) != 2 || list[0].Year != 0 || list[1].Year != 2020 {
		t.Fatalf("list = %+v", list)
	}
}
