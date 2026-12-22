package store

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strconv"
	"time"

	"github.com/thaipt-0042/golib/internal/catalog"
)

// LoadLoans đọc data/loans.csv (id,book_id,member_id,borrowed_at,due_at,returned_at — RFC 3339).
func LoadLoans(path string) ([]catalog.Loan, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	recs, err := csv.NewReader(bytes.NewReader(data)).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	var loans []catalog.Loan
	for i, r := range recs {
		if i == 0 {
			continue // tiêu đề
		}
		var l catalog.Loan
		var errs []error
		var e error
		l.ID, e = strconv.Atoi(r[0])
		errs = append(errs, e)
		l.BookID, e = strconv.Atoi(r[1])
		errs = append(errs, e)
		l.MemberID, e = strconv.Atoi(r[2])
		errs = append(errs, e)
		l.BorrowedAt, e = time.Parse(time.RFC3339, r[3])
		errs = append(errs, e)
		l.DueAt, e = time.Parse(time.RFC3339, r[4])
		errs = append(errs, e)
		if r[5] != "" {
			t, e := time.Parse(time.RFC3339, r[5])
			errs = append(errs, e)
			l.ReturnedAt = &t
		}
		if err := errors.Join(errs...); err != nil {
			return nil, fmt.Errorf("%s dòng %d: %w", path, i+1, err)
		}
		loans = append(loans, l)
	}
	return loans, nil
}

// SaveLoans ghi phiếu mượn ra file (ghi nguyên tử).
func SaveLoans(path string, loans []catalog.Loan) error {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	w.Write([]string{"id", "book_id", "member_id", "borrowed_at", "due_at", "returned_at"})
	for _, l := range loans {
		ret := ""
		if l.ReturnedAt != nil {
			ret = l.ReturnedAt.Format(time.RFC3339)
		}
		w.Write([]string{strconv.Itoa(l.ID), strconv.Itoa(l.BookID), strconv.Itoa(l.MemberID),
			l.BorrowedAt.Format(time.RFC3339), l.DueAt.Format(time.RFC3339), ret})
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return err
	}
	return WriteFileAtomic(path, buf.Bytes())
}
