package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib" // đăng ký driver "pgx"

	"github.com/thaipt-0042/golib/internal/catalog"
)

// ErrInUse: sách còn phiếu mượn tham chiếu, không xoá được.
var ErrInUse = errors.New("book has loans")

// OpenDB mở pool kết nối PostgreSQL và ping thật trong tối đa 5 giây.
func OpenDB(ctx context.Context, dsn string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsn) // chưa kết nối ngay
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil { // kết nối thật
		db.Close()
		return nil, fmt.Errorf("ping db: %w", err)
	}
	return db, nil
}

// PGStore cài Store trên PostgreSQL qua database/sql + pgx.
type PGStore struct {
	db *sql.DB
}

var _ Store = (*PGStore)(nil) // kiểm tra lúc biên dịch

// NewPGStore tạo store dùng chung một pool.
func NewPGStore(db *sql.DB) *PGStore { return &PGStore{db: db} }

// Ping dùng cho GET /health.
func (s *PGStore) Ping(ctx context.Context) error { return s.db.PingContext(ctx) }

// nullYear: năm 0 (chưa rõ) ghi xuống DB là NULL.
func nullYear(y int) sql.Null[int] { return sql.Null[int]{V: y, Valid: y != 0} }

const insertBook = `
INSERT INTO books (isbn, title, author, year, genre, copies, available)
VALUES ($1, $2, $3, $4, $5, $6, $6)
RETURNING id`

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// AddBook thêm sách; trùng ISBN (SQLSTATE 23505) trả catalog.ErrDuplicate.
func (s *PGStore) AddBook(ctx context.Context, b catalog.Book) (catalog.Book, error) {
	b.Available = b.Copies
	err := s.db.QueryRowContext(ctx, insertBook, b.ISBN, b.Title,
		b.Author, nullYear(b.Year), b.Genre, b.Copies).Scan(&b.ID)
	if isUniqueViolation(err) {
		return catalog.Book{}, catalog.ErrDuplicate
	}
	if err != nil {
		return catalog.Book{}, fmt.Errorf("add book: %w", err)
	}
	return b, nil
}

const selectBook = `
SELECT id, isbn, title, author, year, genre, copies, available
FROM books`

type rowScanner interface{ Scan(dest ...any) error }

func scanBook(r rowScanner) (catalog.Book, error) {
	var b catalog.Book
	var year sql.Null[int] // NULL -> {V:0 Valid:false}
	err := r.Scan(&b.ID, &b.ISBN, &b.Title, &b.Author, &year, &b.Genre, &b.Copies, &b.Available)
	b.Year = year.V // NULL -> 0 -> JSON bỏ khoá year (omitzero)
	return b, err
}

// GetBook: sql.ErrNoRows -> catalog.ErrNotFound.
func (s *PGStore) GetBook(ctx context.Context, id int) (catalog.Book, error) {
	b, err := scanBook(s.db.QueryRowContext(ctx, selectBook+" WHERE id = $1", id))
	if errors.Is(err, sql.ErrNoRows) {
		return catalog.Book{}, catalog.ErrNotFound
	}
	if err != nil {
		return catalog.Book{}, fmt.Errorf("get book %d: %w", id, err)
	}
	return b, nil
}

// ListBooks trả mọi sách theo id.
func (s *PGStore) ListBooks(ctx context.Context) ([]catalog.Book, error) {
	rows, err := s.db.QueryContext(ctx, selectBook+" ORDER BY id")
	if err != nil {
		return nil, fmt.Errorf("list books: %w", err)
	}
	defer rows.Close() // trả kết nối về pool

	var books []catalog.Book
	for rows.Next() {
		b, err := scanBook(rows)
		if err != nil {
			return nil, fmt.Errorf("scan book: %w", err)
		}
		books = append(books, b)
	}
	if err := rows.Err(); err != nil { // lỗi giữa chừng vòng lặp
		return nil, fmt.Errorf("list books: %w", err)
	}
	return books, nil
}

// DeleteBook xoá sách; không có -> ErrNotFound, còn phiếu mượn -> ErrInUse.
func (s *PGStore) DeleteBook(ctx context.Context, id int) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM books WHERE id = $1`, id)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" { // foreign_key_violation
		return ErrInUse
	}
	if err != nil {
		return fmt.Errorf("delete book %d: %w", id, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return catalog.ErrNotFound
	}
	return nil
}

// Borrow chạy trọn trong một transaction:
//  1. khoá dòng bạn đọc (FOR UPDATE) để các lần mượn của cùng người xếp hàng;
//  2. đếm phiếu chưa trả, đủ MaxLoans thì từ chối;
//  3. giảm available có điều kiện (available > 0) — an toàn khi mượn đồng thời;
//  4. tạo phiếu, lấy id bằng RETURNING, rồi Commit.
func (s *PGStore) Borrow(ctx context.Context, bookID, memberID int) (catalog.Loan, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return catalog.Loan{}, err
	}
	defer tx.Rollback() // vô hại nếu đã Commit

	var one int
	err = tx.QueryRowContext(ctx, `SELECT 1 FROM members WHERE id = $1 FOR UPDATE`, memberID).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return catalog.Loan{}, catalog.ErrNotFound
	}
	if err != nil {
		return catalog.Loan{}, err
	}
	var active int
	err = tx.QueryRowContext(ctx, `SELECT count(*) FROM loans
		WHERE member_id = $1 AND returned_at IS NULL`, memberID).Scan(&active)
	if err != nil {
		return catalog.Loan{}, err
	}
	if active >= catalog.MaxLoans {
		return catalog.Loan{}, catalog.ErrLimitReached
	}
	res, err := tx.ExecContext(ctx, `UPDATE books SET available = available - 1
		WHERE id = $1 AND available > 0`, bookID)
	if err != nil {
		return catalog.Loan{}, err
	}
	if n, err := res.RowsAffected(); err != nil {
		return catalog.Loan{}, err
	} else if n == 0 { // không có sách, hoặc hết bản
		if _, err := scanBook(tx.QueryRowContext(ctx, selectBook+" WHERE id = $1", bookID)); errors.Is(err, sql.ErrNoRows) {
			return catalog.Loan{}, catalog.ErrNotFound
		}
		return catalog.Loan{}, catalog.ErrNoCopies
	}
	now := Now(ctx).UTC().Truncate(time.Microsecond) // PostgreSQL lưu tới micro giây
	l := catalog.Loan{BookID: bookID, MemberID: memberID, BorrowedAt: now, DueAt: catalog.DueDate(now)}
	err = tx.QueryRowContext(ctx, `INSERT INTO loans (book_id, member_id, borrowed_at, due_at)
		VALUES ($1, $2, $3, $4) RETURNING id`, l.BookID, l.MemberID, l.BorrowedAt, l.DueAt).Scan(&l.ID)
	if err != nil {
		return catalog.Loan{}, err
	}
	if err := tx.Commit(); err != nil {
		return catalog.Loan{}, fmt.Errorf("commit: %w", err)
	}
	return l, nil
}

// ImportBooks thêm nhiều sách trong MỘT transaction bằng prepared statement:
// một dòng lỗi thì không dòng nào được lưu.
func (s *PGStore) ImportBooks(ctx context.Context, books []catalog.Book) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, insertBook)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for i, b := range books {
		if _, err := stmt.ExecContext(ctx, b.ISBN, b.Title, b.Author, nullYear(b.Year), b.Genre, b.Copies); err != nil {
			err = fmt.Errorf("sách thứ %d (ISBN %s): %w", i, b.ISBN, err)
			if isUniqueViolation(err) {
				err = fmt.Errorf("%w: %w", catalog.ErrDuplicate, err)
			}
			return err
		}
	}
	return tx.Commit()
}

// BookYear đọc năm (có thể NULL).
func (s *PGStore) BookYear(ctx context.Context, id int) (sql.Null[int], error) {
	var year sql.Null[int]
	err := s.db.QueryRowContext(ctx, `SELECT year FROM books WHERE id = $1`, id).Scan(&year)
	return year, err // NULL -> {V:0 Valid:false}
}

// SetYear ghi năm; sql.Null[int]{} ghi NULL.
func (s *PGStore) SetYear(ctx context.Context, id int, year sql.Null[int]) error {
	_, err := s.db.ExecContext(ctx, `UPDATE books SET year = $1 WHERE id = $2`, year, id)
	return err
}
