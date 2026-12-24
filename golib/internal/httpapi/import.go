package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/thaipt-0042/golib/internal/catalog"
)

const maxImport = 50 << 20 // 50 MiB

// importBooks đọc mảng JSON rất lớn theo từng phần tử (không nạp cả mảng vào RAM).
func importBooks(r io.Reader, save func(catalog.Book) error) (int, error) {
	dec := json.NewDecoder(r)
	tok, err := dec.Token() // phải mở đầu bằng '['
	if err != nil {
		return 0, err
	}
	if d, ok := tok.(json.Delim); !ok || d != '[' {
		return 0, fmt.Errorf("cần mảng JSON, gặp %v", tok)
	}
	n := 0
	for dec.More() {
		var b catalog.Book
		if err := dec.Decode(&b); err != nil {
			return n, fmt.Errorf("phần tử %d: %w", n, err)
		}
		if err := save(b); err != nil {
			return n, fmt.Errorf("phần tử %d: %w", n, err)
		}
		n++
	}
	if _, err := dec.Token(); err != nil { // đọc ']'
		return n, err
	}
	return n, nil
}

func (a *API) importBooksHandler(w http.ResponseWriter, r *http.Request) {
	if err := checkContentType(r); err != nil {
		writeErr(w, err)
		return
	}
	body := http.MaxBytesReader(w, r.Body, maxImport)
	var books []catalog.Book
	n, err := importBooks(body, func(b catalog.Book) error { // đọc streaming từng phần tử
		b.ID = 0
		books = append(books, b)
		return nil
	})
	if err == nil {
		err = a.store.ImportBooks(r.Context(), books) // ghi một transaction
	}
	var big *http.MaxBytesError
	switch {
	case errors.As(err, &big):
		writeError(w, http.StatusRequestEntityTooLarge, fmt.Sprintf("body vượt quá %d byte", big.Limit))
	case err != nil:
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		writeJSON(w, http.StatusOK, map[string]int{"imported": n})
	}
}
