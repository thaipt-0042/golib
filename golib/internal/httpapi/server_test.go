package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/thaipt-0042/golib/internal/catalog"
	"github.com/thaipt-0042/golib/internal/store"
)

func sampleStore() *store.MemoryStore {
	s := store.NewMemoryStore()
	s.Add(catalog.Book{Title: "Go", Author: "Donovan", Copies: 2, Available: 1})
	s.Add(catalog.Book{Title: "SQL", Copies: 1, Available: 1})
	return s
}

func TestHealth(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder() // ResponseWriter ghi vào bộ nhớ
	NewMux(store.NewMemoryStore()).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if got := rec.Body.String(); got != `{"status":"ok"}` {
		t.Errorf("body = %s", got)
	}
}

func TestHealthMethodNotAllowed(t *testing.T) {
	rec := httptest.NewRecorder()
	NewMux(store.NewMemoryStore()).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/health", nil))
	if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != "GET, HEAD" {
		t.Errorf("status = %d, Allow = %q", rec.Code, rec.Header().Get("Allow"))
	}
}

func TestBooksOverNetwork(t *testing.T) {
	srv := httptest.NewServer(NewMux(sampleStore()))
	defer srv.Close()
	resp, err := srv.Client().Get(srv.URL + "/books")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q", ct)
	}
	var books []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&books); err != nil || len(books) != 2 {
		t.Fatalf("books = %v, err = %v", books, err)
	}
	if _, ok := books[0]["author"]; !ok {
		t.Errorf("thiếu khoá author: %v", books[0])
	}
}

func TestCSRF(t *testing.T) {
	mux := NewMux(sampleStore())
	MountReload(mux, func() (int, error) { return 2, nil })
	h, err := Protect(mux)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name    string
		headers map[string]string
		want    int
	}{
		{"cross-site", map[string]string{"Sec-Fetch-Site": "cross-site"}, 403},
		{"same-origin", map[string]string{"Sec-Fetch-Site": "same-origin"}, 200},
		{"không header (curl, server-to-server)", nil, 200},
		{"cross-site từ trusted origin", map[string]string{"Sec-Fetch-Site": "cross-site", "Origin": TrustedOrigin}, 200},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/admin/reload", nil)
			for k, v := range tc.headers {
				req.Header.Set(k, v)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Errorf("status = %d, want %d", rec.Code, tc.want)
			}
		})
	}
	// GET không đổi dữ liệu: cross-site vẫn được
	req := httptest.NewRequest(http.MethodGet, "/books", nil)
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Errorf("GET /books cross-site = %d, want 200", rec.Code)
	}
}
