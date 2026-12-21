package store

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"

	"github.com/thaipt-0042/golib/internal/catalog"
)

var csvHeader = []string{"id", "isbn", "title", "author", "year", "genre", "copies", "available"}

// ReadBooks đọc catalog từ bất kỳ io.Reader nào (file, chuỗi, mạng).
func ReadBooks(r io.Reader) ([]catalog.Book, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = 8               // mỗi dòng đúng 8 cột
	if _, err := cr.Read(); err != nil { // bỏ dòng tiêu đề
		return nil, fmt.Errorf("đọc tiêu đề: %w", err)
	}
	var books []catalog.Book
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break // hết dữ liệu: kết thúc bình thường
		}
		if err != nil {
			return nil, err // *csv.ParseError đã có số dòng
		}
		b, err := parseBook(rec)
		if err != nil {
			line, _ := cr.FieldPos(0)
			return nil, fmt.Errorf("dòng %d: %w", line, err)
		}
		books = append(books, b)
	}
	return books, nil
}

// parseBook đổi một bản ghi 8 cột thành Book.
func parseBook(rec []string) (catalog.Book, error) {
	var b catalog.Book
	var err error
	ints := []struct {
		name string
		s    string
		dst  *int
	}{{"id", rec[0], &b.ID}, {"year", rec[4], &b.Year}, {"copies", rec[6], &b.Copies}, {"available", rec[7], &b.Available}}
	for _, f := range ints {
		if *f.dst, err = strconv.Atoi(f.s); err != nil {
			return b, fmt.Errorf("cột %s: %w", f.name, err)
		}
	}
	if b.Genre, err = catalog.ParseGenre(rec[5]); err != nil {
		return b, fmt.Errorf("cột genre: %w", err)
	}
	b.ISBN, b.Title, b.Author = rec[1], rec[2], rec[3]
	return b, nil
}

// WriteBooks ghi catalog ra bất kỳ io.Writer nào.
func WriteBooks(w io.Writer, books []catalog.Book) error {
	cw := csv.NewWriter(w)
	if err := cw.Write(csvHeader); err != nil {
		return err
	}
	for _, b := range books {
		err := cw.Write([]string{
			strconv.Itoa(b.ID), b.ISBN, b.Title, b.Author,
			strconv.Itoa(b.Year), b.Genre.String(),
			strconv.Itoa(b.Copies), strconv.Itoa(b.Available),
		}) // tên có dấu phẩy được tự bọc ngoặc kép
		if err != nil {
			return err
		}
	}
	cw.Flush()        // đẩy phần còn trong buffer xuống w
	return cw.Error() // lỗi của mọi lần Write/Flush trước đó
}
