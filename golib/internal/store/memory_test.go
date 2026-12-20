package store

import (
	"testing"

	"github.com/thaipt-0042/golib/internal/catalog"
)

func TestMemoryStore(t *testing.T) {
	s := NewMemoryStore()
	titles := []string{"Clean Code", "Go in Action", "Learning Go"}
	tests := []struct {
		name string
		run  func(t *testing.T)
	}{
		{"Add cấp ID 1, 2, 3", func(t *testing.T) {
			for i, title := range titles {
				if id := s.Add(catalog.Book{Title: title, Copies: 2, Available: 1}); id != i+1 {
					t.Errorf("Add(%q) = %d, want %d", title, id, i+1)
				}
			}
		}},
		{"Get ID không tồn tại", func(t *testing.T) {
			if _, ok := s.Get(99); ok {
				t.Error("Get(99) ok = true, want false")
			}
		}},
		{"Update ID lạ", func(t *testing.T) {
			if s.Update(catalog.Book{ID: 42}) {
				t.Error("Update(ID 42) = true, want false")
			}
		}},
		{"Update ID có thật", func(t *testing.T) {
			b, _ := s.Get(2)
			b.Available = 0
			if !s.Update(b) {
				t.Error("Update(ID 2) = false")
			}
		}},
		{"List sắp xếp theo ID", func(t *testing.T) {
			list := s.List()
			for i, b := range list {
				if b.ID != i+1 {
					t.Fatalf("List()[%d].ID = %d", i, b.ID)
				}
			}
		}},
		{"CountAvailable", func(t *testing.T) {
			if n := CountAvailable(s); n != 2 {
				t.Errorf("CountAvailable = %d, want 2", n)
			}
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
