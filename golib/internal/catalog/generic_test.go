package catalog

import (
	"slices"
	"testing"
)

var books3 = []Book{
	{Title: "Dế Mèn phiêu lưu ký", Year: 1941, Copies: 2, Available: 2},
	{Title: "Số Đỏ", Year: 1936, Copies: 1, Available: 0},
	{Title: "Tắt đèn", Year: 1939, Copies: 3, Available: 1},
}

func TestFilter(t *testing.T) {
	got := Filter(books3, func(b Book) bool { return b.Available > 0 })
	if len(got) != 2 {
		t.Errorf("len(Filter) = %d, want 2", len(got))
	}
}

func TestMap(t *testing.T) {
	got := Map(books3, func(b Book) int { return b.Year })
	if want := []int{1941, 1936, 1939}; !slices.Equal(got, want) {
		t.Errorf("Map = %v, want %v", got, want)
	}
}

func TestMaxOf(t *testing.T) {
	if got, ok := MaxOf([]int{2019, 2023, 2021}); got != 2023 || !ok {
		t.Errorf("MaxOf(int) = %d, %t; want 2023, true", got, ok)
	}
	if got, ok := MaxOf([]string{"SQL", "Go", "AI"}); got != "SQL" || !ok {
		t.Errorf("MaxOf(string) = %q, %t; want SQL, true", got, ok)
	}
	if got, ok := MaxOf([]int{}); got != 0 || ok {
		t.Errorf("MaxOf(rỗng) = %d, %t; want 0, false", got, ok)
	}
}
