package httpapi

import (
	"bytes"
	"context"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/thaipt-0042/golib/internal/catalog"
	"github.com/thaipt-0042/golib/internal/store"
)

// newTestAPI tạo API trên MemoryStore dữ liệu cố định; log ghi vào buffer.
//
//	#1 Go   (2 bản, còn 2)   #2 SQL (1 bản, còn 0)   #3 HTTP (3 bản, còn 3)
func newTestAPI(t *testing.T) (*API, *bytes.Buffer) {
	t.Helper()
	s := store.NewMemoryStore()
	s.Add(catalog.Book{ISBN: "9780000000001", Title: "Go", Copies: 2, Available: 2})
	s.Add(catalog.Book{ISBN: "9780000000002", Title: "SQL", Copies: 1, Available: 0})
	s.Add(catalog.Book{ISBN: "9780000000003", Title: "HTTP", Copies: 3, Available: 3})
	var buf bytes.Buffer
	return New(s, slog.New(slog.NewTextHandler(&buf, nil)), map[string]int{"k-alice": 1, "k-bob": 2}), &buf
}

func TestRoutes(t *testing.T) {
	// Cột chi*: kỳ vọng riêng cho ChiRoutes khi khác ServeMux (-1 = giống std).
	//   - 405: ServeMux trả Allow "GET, HEAD" (GET tự nhận HEAD); chi chỉ trả "GET".
	//   - HEAD /books/1: ServeMux 200; chi không tự xử lý HEAD nên 405.
	tests := []struct {
		name, method, target, key, body string
		want                            int
		allow, location                 string
		chiWant                         int
		chiAllow                        string
	}{
		{"health", "GET", "/health", "", "", 200, "", "", -1, ""},
		{"list", "GET", "/books", "", "", 200, "", "", -1, ""},
		{"get ok", "GET", "/books/1", "", "", 200, "", "", -1, ""},
		{"bad id", "GET", "/books/abc", "", "", 400, "", "", -1, ""},
		{"id âm", "GET", "/books/-1", "", "", 400, "", "", -1, ""},
		{"missing id", "GET", "/books/99", "", "", 404, "", "", -1, ""},
		{"path lạ", "GET", "/authors", "", "", 404, "", "", -1, ""},
		{"405", "DELETE", "/books/1", "", "", 405, "GET, HEAD", "", 405, "GET"},
		{"HEAD", "HEAD", "/books/1", "", "", 200, "", "", 405, "GET"},
		{"no key book", "POST", "/books", "", `{"isbn":"9780000000009","title":"Rust","copies":1}`, 401, "", "", -1, ""},
		{"sai key", "POST", "/books", "k-eve", `{"isbn":"9780000000009","title":"Rust","copies":1}`, 401, "", "", -1, ""},
		{"create", "POST", "/books", "k-alice", `{"isbn":"9780000000009","title":"Rust","copies":1}`, 201, "", "/books/4", -1, ""},
		{"trùng ISBN", "POST", "/books", "k-alice", `{"isbn":"9780000000001","title":"Go 2","copies":1}`, 409, "", "", -1, ""},
		{"JSON hỏng", "POST", "/books", "k-alice", `{`, 400, "", "", -1, ""},
		{"no key loan", "POST", "/loans", "", `{"book_id":1}`, 401, "", "", -1, ""},
		{"loan", "POST", "/loans", "k-alice", `{"book_id":1}`, 201, "", "", -1, ""},
		{"hết bản", "POST", "/loans", "k-alice", `{"book_id":2}`, 409, "", "", -1, ""},
		{"loan sách lạ", "POST", "/loans", "k-alice", `{"book_id":99}`, 404, "", "", -1, ""},
		{"panic", "GET", "/debug/panic", "", "", 500, "", "", -1, ""},
		{"admin stats", "GET", "/admin/stats", "k-alice", "", 200, "", "", -1, ""},
		{"admin no key", "GET", "/admin/stats", "", "", 401, "", "", -1, ""},
		{"admin 405", "POST", "/admin/stats", "k-alice", "", 405, "GET, HEAD", "", -1, ""},
		{"admin delete", "DELETE", "/admin/books/3", "k-alice", "", 204, "", "", -1, ""},
	}
	for _, router := range []string{"std", "chi"} {
		for _, tt := range tests {
			t.Run(router+"/"+tt.name, func(t *testing.T) {
				a, _ := newTestAPI(t)
				h := a.Routes()
				want, allow := tt.want, tt.allow
				if router == "chi" {
					h = a.ChiRoutes()
					if tt.chiWant != -1 {
						want, allow = tt.chiWant, tt.chiAllow
					}
				}
				req := httptest.NewRequest(tt.method, tt.target, strings.NewReader(tt.body))
				if tt.body != "" {
					req.Header.Set("Content-Type", "application/json")
				}
				if tt.key != "" {
					req.Header.Set("X-API-Key", tt.key)
				}
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, req)
				if rec.Code != want {
					t.Fatalf("got %d, want %d; body=%s", rec.Code, want, rec.Body)
				}
				if got := rec.Header().Get("Allow"); got != allow {
					t.Errorf("Allow = %q, want %q", got, allow)
				}
				if got := rec.Header().Get("Location"); got != tt.location {
					t.Errorf("Location = %q, want %q", got, tt.location)
				}
			})
		}
	}
}

// Thứ tự Chain(mux, a.logging, a.recoverer): recoverer ở trong nên logging vẫn ghi status=500.
// Đổi thành Chain(mux, a.recoverer, a.logging) thì panic bay qua logging -> test này FAIL.
func TestPanicLogged(t *testing.T) {
	a, logs := newTestAPI(t)
	rec := httptest.NewRecorder()
	a.Routes().ServeHTTP(rec, httptest.NewRequest("GET", "/debug/panic", nil))
	out := logs.String()
	for _, want := range []string{"level=ERROR msg=panic value=boom", "status=500"} {
		if !strings.Contains(out, want) {
			t.Errorf("log thiếu %q:\n%s", want, out)
		}
	}
	if body := rec.Body.String(); body != "{\"error\":\"internal error\"}\n" {
		t.Errorf("body = %q", body)
	}
}

func TestLoanLimitAndMemberID(t *testing.T) {
	a, _ := newTestAPI(t)
	h := a.Routes()
	post := func(book string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "/loans", strings.NewReader(`{"book_id":`+book+`}`))
		req.Header.Set("X-API-Key", "k-alice")
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	for i, book := range []string{"1", "3", "1"} {
		if rec := post(book); rec.Code != 201 || !strings.Contains(rec.Body.String(), `"member_id":1`) {
			t.Fatalf("lần %d: %d %s", i+1, rec.Code, rec.Body)
		}
	}
	if rec := post("3"); rec.Code != 409 || rec.Body.String() != "{\"error\":\"loan limit reached\"}\n" {
		t.Fatalf("cuốn thứ 4: %d %s", rec.Code, rec.Body)
	}
}

func TestRunShutdown(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	ln.Close()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- Run(ctx, NewServer(addr, NewMux(store.NewMemoryStore()))) }()
	for range 50 { // chờ server lên
		if resp, err := http.Get("http://" + addr + "/health"); err == nil {
			resp.Body.Close()
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatalf("Run = %v, want nil", err)
	}
}
