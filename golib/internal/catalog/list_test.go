package catalog

import (
	"slices"
	"strconv"
	"testing"
)

func TestListMap(t *testing.T) {
	books := List[Book]{{Title: "Go", Year: 2023}, {Title: "SQL", Year: 2019}}

	// F được suy luận là string từ đối số hàm
	titles := books.Map(func(b Book) string { return b.Title })
	t.Logf("Map trả %v", titles)
	if want := (List[string]{"Go", "SQL"}); !slices.Equal(titles, want) {
		t.Errorf("Map (suy luận) = %v, want %v", titles, want)
	}

	// chỉ định tường minh F = string
	years := books.Map[string](func(b Book) string { return strconv.Itoa(b.Year) })
	if want := (List[string]{"2023", "2019"}); !slices.Equal(years, want) {
		t.Errorf("Map[string] = %v, want %v", years, want)
	}
}

func TestListFilter(t *testing.T) {
	books := List[Book]{{Title: "Go", Year: 2023}, {Title: "SQL", Year: 2019}}
	got := books.Filter(func(b Book) bool { return b.Year > 2020 })
	if len(got) != 1 || got[0].Title != "Go" {
		t.Errorf("Filter = %v", got)
	}
}

func TestSumVND(t *testing.T) {
	fees := []VND{5000, 15000, 100000}
	if got := Sum(fees...); got != VND(120000) {
		t.Errorf("Sum = %v, want 120000", got)
	}
}
