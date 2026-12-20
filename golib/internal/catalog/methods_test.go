package catalog

import (
	"testing"
	"time"
)

func TestGenreString(t *testing.T) {
	if Tech.String() != "Tech" || Genre(9).String() != "Genre(9)" {
		t.Errorf("Tech = %q, Genre(9) = %q", Tech.String(), Genre(9).String())
	}
	if !Tech.Valid() || Genre(9).Valid() {
		t.Error("Valid sai")
	}
}

func TestBookMethods(t *testing.T) {
	b := Book{ID: 1, Title: "Go", Year: 2015, Genre: Tech, Copies: 2, Available: 2}
	got := []bool{b.Borrow(), b.Borrow(), b.Borrow()}
	if !got[0] || !got[1] || got[2] {
		t.Errorf("Borrow x3 = %v, want [true true false]", got)
	}
	if s := b.String(); s != "#1 Go (2015) [Tech] 0/2" {
		t.Errorf("String = %q", s)
	}
	b.Return()
	b.Return()
	b.Return()
	if b.Available != 2 {
		t.Errorf("Available = %d, want 2", b.Available)
	}
}

func TestLoanReturned(t *testing.T) {
	var l Loan
	if l.IsReturned() {
		t.Error("phiếu mới đã trả?")
	}
	l.MarkReturned(time.Now())
	if !l.IsReturned() {
		t.Error("MarkReturned không có tác dụng")
	}
}

func TestDescribe(t *testing.T) {
	eb := EBook{Book: Book{Title: "Learning Go", Year: 2024, Copies: 1, Available: 1}, FileSizeMB: 12}
	tests := []struct {
		in   any
		want string
	}{
		{42, "int 42"},
		{"Go", `string "Go"`},
		{Tech, "Stringer Tech"},
		{3.14, "kiểu khác float64"},
		{nil, "nil"},
		{eb, "Stringer #0 Learning Go (2024) [Fiction] 1/1 [ebook 12MB]"},
	}
	for _, tc := range tests {
		if got := Describe(tc.in); got != tc.want {
			t.Errorf("Describe(%v) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
