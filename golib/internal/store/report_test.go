package store

import (
	"testing"

	"github.com/thaipt-0042/golib/internal/catalog"
)

// fakeReader chỉ cài 2 method của BookReader — không cần MemoryStore.
type fakeReader struct{ books []catalog.Book }

func (f fakeReader) Get(id int) (catalog.Book, bool) {
	for _, b := range f.books {
		if b.ID == id {
			return b, true
		}
	}
	return catalog.Book{}, false
}

func (f fakeReader) List() []catalog.Book { return f.books }

func TestReport(t *testing.T) {
	r := fakeReader{books: []catalog.Book{
		{ID: 1, Copies: 3, Available: 1},
		{ID: 2, Copies: 2, Available: 2},
	}}
	if got := Report(r); got != "3/5 bản trên kệ" {
		t.Errorf("Report = %q", got)
	}
}
