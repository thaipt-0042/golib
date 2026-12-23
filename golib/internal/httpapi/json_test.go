package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/thaipt-0042/golib/internal/catalog"
)

func TestBookJSON(t *testing.T) {
	returned := time.Date(2026, 10, 20, 10, 0, 0, 0, time.UTC)
	_ = returned
	tests := []struct {
		name string
		v    any
		want string
	}{
		{"sách đủ trường", catalog.Book{ID: 1, ISBN: "9780134190440", Title: "The Go Programming Language",
			Author: "Donovan, Kernighan", Year: 2015, Genre: catalog.Tech, Copies: 2, Available: 1},
			`{"id":1,"isbn":"9780134190440","title":"The Go Programming Language","author":"Donovan, Kernighan","year":2015,"genre":"tech","copies":2,"available":1}`},
		{"thiếu author và year", catalog.Book{ID: 2, ISBN: "9786041000002", Title: "Vũ trụ", Genre: catalog.Science, Copies: 1, Available: 1},
			`{"id":2,"isbn":"9786041000002","title":"Vũ trụ","genre":"science","copies":1,"available":1}`},
		{"phiếu chưa trả", toLoanJSON(catalog.Loan{ID: 1, BookID: 1, MemberID: 2,
			BorrowedAt: time.Date(2026, 10, 8, 9, 30, 0, 0, catalog.VN), DueAt: time.Date(2026, 10, 22, 9, 30, 0, 0, catalog.VN)}),
			`{"id":1,"book_id":1,"member_id":2,"borrowed_at":"2026-10-08T09:30:00+07:00","due_at":"2026-10-22"}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := json.Marshal(tc.v)
			if err != nil || string(got) != tc.want {
				t.Errorf("got  %s (%v)\nwant %s", got, err, tc.want)
			}
		})
	}
	var g catalog.Genre
	if err := json.Unmarshal([]byte(`"history"`), &g); err != nil || g != catalog.History {
		t.Errorf("UnmarshalText = %v, %v", g, err)
	}
}

// Bảng 6 trường hợp của POST /books, chạy cho cả decoder v1 và v2.
func TestCreateBook(t *testing.T) {
	big := `{"isbn":"` + strings.Repeat("9", 2<<20) + `"}` // ~2 MiB
	tests := []struct {
		name, ctype, body string
		want              int
		contains          string
	}{
		{"hợp lệ", "application/json", `{"isbn":"9780134190440","title":"Go","copies":1}`, 201, ""},
		{"sai Content-Type", "", `{"isbn":"9780134190440","title":"Go","copies":1}`, 415, ""},
		{"sai cú pháp", "application/json", `{"isbn":"1",}`, 400, "byte 13"},
		{"khoá lạ", "application/json", `{"id":5,"isbn":"9780134190440","title":"Go","copies":1}`, 400, `unknown field \"id\"`},
		{"vi phạm quy tắc", "application/json", `{"isbn":"123","title":" ","copies":0}`, 422, ""},
		{"body 2 MiB", "application/json", big, 413, ""},
	}
	for _, ver := range []string{"v1", "v2"} {
		for _, tc := range tests {
			t.Run(ver+"/"+tc.name, func(t *testing.T) {
				a, _ := newTestAPI(t)
				if ver == "v2" {
					a.UseJSONv2()
				}
				req := httptest.NewRequest("POST", "/books", strings.NewReader(tc.body))
				req.Header.Set("X-API-Key", "k-alice")
				if tc.ctype != "" {
					req.Header.Set("Content-Type", tc.ctype)
				}
				rec := httptest.NewRecorder()
				a.Routes().ServeHTTP(rec, req)
				if rec.Code != tc.want {
					t.Fatalf("got %d, want %d; body=%.200s", rec.Code, tc.want, rec.Body)
				}
				if tc.contains != "" && ver == "v1" && !strings.Contains(rec.Body.String(), tc.contains) {
					t.Errorf("body %s thiếu %q", rec.Body, tc.contains)
				}
				if tc.want == 201 && rec.Header().Get("Location") != "/books/4" {
					t.Errorf("Location = %q", rec.Header().Get("Location"))
				}
				if tc.want == 422 {
					var eb errorBody
					json.Unmarshal(rec.Body.Bytes(), &eb)
					for _, f := range []string{"isbn", "title", "copies"} {
						if _, ok := eb.Fields[f]; !ok {
							t.Errorf("fields thiếu %q: %v", f, eb.Fields)
						}
					}
				}
				t.Logf("%d %.120s", rec.Code, strings.TrimSpace(rec.Body.String()))
			})
		}
	}
}

func TestDateJSON(t *testing.T) {
	var l struct {
		DueAt Date `json:"due_at"`
	}
	err := json.Unmarshal([]byte(`{"due_at":"22/10/2026"}`), &l)
	if err == nil || !strings.Contains(err.Error(), "YYYY-MM-DD") {
		t.Fatalf("err = %v", err)
	}
	if err := json.Unmarshal([]byte(`{"due_at":"2026-10-22"}`), &l); err != nil || time.Time(l.DueAt).Day() != 22 {
		t.Fatalf("parse = %v, %v", time.Time(l.DueAt), err)
	}
}

func post(t *testing.T, h http.Handler, path, key, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest("POST", path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.Header.Set("X-API-Key", key)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestLoanDueDate(t *testing.T) {
	a, _ := newTestAPI(t)
	rec := post(t, a.Routes(), "/loans", "k-alice", `{"book_id":1,"date":"2026-10-08"}`)
	if rec.Code != 201 || !strings.Contains(rec.Body.String(), `"due_at":"2026-10-22"`) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	rec = post(t, a.Routes(), "/loans", "k-alice", `{"book_id":1,"date":"08/10/2026"}`)
	if rec.Code != 422 || !strings.Contains(rec.Body.String(), "YYYY-MM-DD") {
		t.Fatalf("ngày sai: %d %s", rec.Code, rec.Body)
	}
}

func TestEvents(t *testing.T) {
	a, _ := newTestAPI(t)
	tests := []struct {
		body string
		want int
		resp string
	}{
		{`{"type":"loan.returned","data":{"loan_id":42}}`, 200, `{"result":"trả phiếu 42"}`},
		{`{"type":"book.created","data":{"title":"Rust"}}`, 200, `{"result":"sách mới: Rust"}`},
		{`{"type":"x","data":{}}`, 422, `{"error":"loại event lạ: \"x\""}`},
		{`{"type":"loan.returned","data":{"loan_id":1,"returned_on":"2026/10/25"}}`, 422, ""},
	}
	for _, tc := range tests {
		rec := post(t, a.Routes(), "/events", "", tc.body)
		if rec.Code != tc.want || (tc.resp != "" && strings.TrimSpace(rec.Body.String()) != tc.resp) {
			t.Errorf("%s -> %d %s", tc.body, rec.Code, rec.Body)
		}
	}
}

func TestImport(t *testing.T) {
	var buf bytes.Buffer
	buf.WriteString("[")
	for i := range 1000 {
		if i > 0 {
			buf.WriteString(",")
		}
		fmt.Fprintf(&buf, `{"isbn":"979%010d","title":"Sách %d","copies":1}`, i, i)
	}
	buf.WriteString("]")
	a, _ := newTestAPI(t)
	rec := post(t, a.Routes(), "/books/import", "k-alice", buf.String())
	if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != `{"imported":1000}` {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	rec = post(t, a.Routes(), "/books/import", "k-alice", `[{"isbn":"1","title":"a"},{"id":"x"}]`)
	if rec.Code != 400 || !strings.HasPrefix(rec.Body.String(), `{"error":"phần tử 1:`) {
		t.Fatalf("phần tử lỗi: %d %s", rec.Code, rec.Body)
	}
	t.Logf("phần tử lỗi -> %d %s", rec.Code, strings.TrimSpace(rec.Body.String()))
}

// BenchmarkImport đo thời gian/bộ nhớ khi nhập 10.000 sách bằng streaming.
func BenchmarkImport(b *testing.B) {
	var buf bytes.Buffer
	buf.WriteString("[")
	for i := range 10_000 {
		if i > 0 {
			buf.WriteString(",")
		}
		fmt.Fprintf(&buf, `{"isbn":"979%010d","title":"Sách %d","copies":1}`, i, i)
	}
	buf.WriteString("]")
	data := buf.Bytes()
	b.ReportAllocs()
	for b.Loop() {
		n, err := importBooks(bytes.NewReader(data), func(catalog.Book) error { return nil })
		if err != nil || n != 10_000 {
			b.Fatal(n, err)
		}
	}
}
