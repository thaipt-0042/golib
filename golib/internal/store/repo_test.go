package store

import (
	"testing"

	"github.com/thaipt-0042/golib/internal/catalog"
)

func newBookRepo() *Repo[string, catalog.Book] {
	r := NewRepo[string, catalog.Book]()
	r.Put("9786041000001", catalog.Book{ISBN: "9786041000001", Title: "Dế Mèn phiêu lưu ký"})
	r.Put("9786041000003", catalog.Book{ISBN: "9786041000003", Title: "Tắt đèn"})
	return r
}

func TestRepoPutGet(t *testing.T) {
	r := newBookRepo()
	got, ok := r.Get("9786041000003")
	if !ok || got.Title != "Tắt đèn" {
		t.Errorf("Get = %v, %t; want Tắt đèn, true", got, ok)
	}
}

func TestRepoGetMissing(t *testing.T) {
	r := newBookRepo()
	got, ok := r.Get("000")
	t.Logf("got == catalog.Book{}: %t", got == catalog.Book{})
	if ok || got != (catalog.Book{}) {
		t.Errorf("Get(000) = %v, %t; want Book{}, false", got, ok)
	}
}

func TestRepoDelete(t *testing.T) {
	r := newBookRepo()
	before := r.Len()
	r.Delete("9786041000001")
	if r.Len() != before-1 {
		t.Errorf("Len = %d, want %d", r.Len(), before-1)
	}
}

func TestRepoIndependent(t *testing.T) {
	books := newBookRepo()
	members := NewRepo[int, catalog.Member]()
	members.Put(1, catalog.Member{ID: 1, Name: "An"})
	books.Delete("9786041000001")
	if members.Len() != 1 || books.Len() != 1 {
		t.Errorf("members.Len = %d, books.Len = %d; want 1, 1", members.Len(), books.Len())
	}
	if m, ok := members.Get(1); !ok || m.Name != "An" {
		t.Errorf("members.Get(1) = %v, %t", m, ok)
	}
}
