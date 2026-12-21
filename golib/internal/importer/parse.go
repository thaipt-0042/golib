package importer

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/thaipt-0042/golib/internal/catalog"
)

// parseLine đọc dòng "ISBN;Title;Year"; dòng sai trả error.
func parseLine(ln string) (catalog.Book, error) {
	f := strings.Split(ln, ";")
	if len(f) != 3 {
		return catalog.Book{}, fmt.Errorf("dòng %q: cần 3 cột ISBN;Title;Year", ln)
	}
	year, err := strconv.Atoi(strings.TrimSpace(f[2]))
	if err != nil {
		return catalog.Book{}, fmt.Errorf("dòng %q: năm: %w", ln, err)
	}
	isbn, title := strings.TrimSpace(f[0]), strings.TrimSpace(f[1])
	if isbn == "" || title == "" {
		return catalog.Book{}, fmt.Errorf("dòng %q: thiếu ISBN hoặc tên", ln)
	}
	return catalog.Book{ISBN: isbn, Title: title, Year: year, Copies: 1, Available: 1}, nil
}
