package catalog

import (
	"errors"
	"slices"
	"testing"
)

func TestNormalizeAuthor(t *testing.T) {
	got := NormalizeAuthor("nguyễn nhật ánh")
	want := "Nguyễn Nhật Ánh"
	if got != want {
		t.Errorf("NormalizeAuthor() = %q, want %q", got, want)
	}
}

func loadSample(t *testing.T) *Catalog {
	t.Helper()
	c := NewCatalog()
	for _, b := range SampleBooks() {
		if err := c.Add(b); err != nil {
			t.Fatalf("Add(%s): %v", b.ISBN, err)
		}
	}
	return c
}

func TestCatalog(t *testing.T) {
	c := loadSample(t)
	tests := []struct {
		name string
		run  func(t *testing.T)
	}{
		{"nạp 5 sách", func(t *testing.T) {
			if c.Len() != 5 {
				t.Errorf("Len = %d, want 5", c.Len())
			}
		}},
		{"thêm trùng ISBN", func(t *testing.T) {
			err := c.Add(Book{ISBN: "9786041000001", Title: "Bản trùng"})
			if !errors.Is(err, ErrDuplicate) {
				t.Errorf("Add trùng = %v, want ErrDuplicate", err)
			}
		}},
		{"xoá sách thứ 2", func(t *testing.T) {
			if !c.Remove("9786041000002") {
				t.Error(`Remove("9786041000002") = false, want true`)
			}
		}},
		{"xoá ISBN không tồn tại", func(t *testing.T) {
			if c.Remove("000") {
				t.Error(`Remove("000") = true, want false`)
			}
		}},
		{"Find sách thứ 5 sau khi xoá", func(t *testing.T) {
			b, ok := c.Find("9786041000005")
			if !ok || b.Title != "Go" {
				t.Errorf("Find = %v, %t; want Go, true", b.Title, ok)
			}
			if c.Len() != 4 {
				t.Errorf("Len = %d, want 4", c.Len())
			}
		}},
	}
	for _, tc := range tests { // chạy tuần tự: các bước phụ thuộc nhau
		t.Run(tc.name, tc.run)
	}
}

func TestCatalogGroupByGenre(t *testing.T) {
	c := loadSample(t)
	if n := len(c.GroupByGenre()[Fiction]); n != 2 {
		t.Errorf("GroupByGenre()[Fiction] có %d phần tử, want 2", n)
	}
	counts := c.CountByGenre()
	want := map[Genre]int{Fiction: 2, Science: 1, History: 1, Tech: 1}
	for g, n := range want {
		if counts[g] != n {
			t.Errorf("CountByGenre()[%d] = %d, want %d", g, counts[g], n)
		}
	}
}

func TestCatalogSortedByYear(t *testing.T) {
	c := loadSample(t)
	sorted := c.SortedByYear()
	var titles []string
	for _, b := range sorted {
		titles = append(titles, b.Title)
	}
	want := []string{"Go", "Vũ trụ", "Dế Mèn phiêu lưu ký", "Số Đỏ", "Đại Việt sử ký"}
	if !slices.Equal(titles, want) {
		t.Errorf("SortedByYear = %v, want %v", titles, want)
	}
	// thứ tự gốc không đổi
	if first := c.Books()[0].Title; first != "Dế Mèn phiêu lưu ký" {
		t.Errorf("thứ tự gốc bắt đầu bằng %q", first)
	}
}

func TestCatalogByAuthor(t *testing.T) {
	c := loadSample(t)
	tests := []struct { // struct ẩn danh làm bảng test
		author string
		want   []Book
	}{
		{"Tô Hoài", []Book{SampleBooks()[0]}},
		{"không có", []Book{}},
	}
	for _, tc := range tests {
		got := c.ByAuthor(tc.author)
		if got == nil {
			t.Errorf("ByAuthor(%q) = nil, want slice rỗng khác nil", tc.author)
		}
		if len(got) != len(tc.want) {
			t.Fatalf("ByAuthor(%q) len = %d, want %d", tc.author, len(got), len(tc.want))
		}
		for i := range got {
			if got[i] != tc.want[i] { // Book so sánh được bằng ==
				t.Errorf("ByAuthor(%q)[%d] = %+v, want %+v", tc.author, i, got[i], tc.want[i])
			}
		}
	}
}
