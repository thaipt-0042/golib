package catalog

import (
	"slices"
	"testing"
)

var sampleBooks = []Book{
	{ISBN: "9786041000001", Title: "Dế Mèn phiêu lưu ký", Copies: 2, Available: 2},
	{ISBN: "9786041000002", Title: "Số Đỏ", Copies: 1, Available: 0},
	{ISBN: "9786041000003", Title: "Tắt đèn", Copies: 3, Available: 1},
}

func TestOnShelfSeqCollect(t *testing.T) {
	var titles []string
	for _, b := range slices.Collect(OnShelfSeq(sampleBooks)) {
		titles = append(titles, b.Title)
	}
	t.Logf("Collect: %v", titles)
	if want := []string{"Dế Mèn phiêu lưu ký", "Tắt đèn"}; !slices.Equal(titles, want) {
		t.Errorf("got %v, want %v", titles, want)
	}
}

func TestOnShelfSeqBreak(t *testing.T) {
	runs := 0
	for range OnShelfSeq(sampleBooks) {
		runs++
		break // yield trả false: OnShelf phải return ngay
	}
	t.Logf("thân vòng lặp chạy %d lần", runs)
	if runs != 1 {
		t.Errorf("runs = %d, want 1", runs)
	}
}

func TestIndexed(t *testing.T) {
	var got []string
	for n, title := range Indexed(sampleBooks) {
		if n == 2 {
			got = append(got, title)
		}
	}
	if !slices.Equal(got, []string{"Số Đỏ"}) {
		t.Errorf("got %v", got)
	}
}
