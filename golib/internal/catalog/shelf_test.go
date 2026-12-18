package catalog

import "testing"

func TestBorrow(t *testing.T) {
	avail := 1
	if ok := Borrow(&avail); !ok || avail != 0 {
		t.Fatalf("lần 1: Borrow = %t, avail = %d; want true, 0", ok, avail)
	}
	if ok := Borrow(&avail); ok || avail != 0 {
		t.Fatalf("lần 2: Borrow = %t, avail = %d; want false, 0", ok, avail)
	}
}

func TestReturnNotExceedCopies(t *testing.T) {
	avail := 0
	Return(&avail, 1)
	Return(&avail, 1)
	if avail != 1 {
		t.Errorf("avail = %d, want 1", avail)
	}
}

func TestBorrowByValueKeepsCaller(t *testing.T) {
	avail := 1
	BorrowByValue(avail)
	if avail != 1 {
		t.Errorf("avail = %d, want 1 (truyền tham trị)", avail)
	}
}

func TestNewIDGen(t *testing.T) {
	a, b := NewIDGen(1), NewIDGen(100)
	got := []int{a(), a(), a(), b(), a()}
	want := []int{1, 2, 3, 100, 4}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}
