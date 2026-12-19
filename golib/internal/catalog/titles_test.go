package catalog

import (
	"fmt"
	"slices"
	"testing"
)

// benchBooks: 1.000 sách dựng sẵn cho benchmark.
var benchBooks = func() []Book {
	out := make([]Book, 1000)
	for i := range out {
		out[i] = Book{ID: i + 1, ISBN: fmt.Sprintf("978604%07d", i), Title: fmt.Sprintf("Sách %d", i)}
	}
	return out
}()

func TestTitlesSame(t *testing.T) {
	if !slices.Equal(TitlesGrow(benchBooks), TitlesPrealloc(benchBooks)) {
		t.Error("TitlesGrow và TitlesPrealloc khác nhau")
	}
	if len(IndexByISBN(benchBooks)) != 1000 {
		t.Error("IndexByISBN thiếu phần tử")
	}
}

func BenchmarkTitlesGrow(b *testing.B) {
	for b.Loop() { // Go 1.24+: thay cho for i := 0; i < b.N; i++
		TitlesGrow(benchBooks)
	}
}

func BenchmarkTitlesPrealloc(b *testing.B) {
	for b.Loop() {
		TitlesPrealloc(benchBooks)
	}
}
