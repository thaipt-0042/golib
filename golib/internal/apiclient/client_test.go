package apiclient

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestListBooksOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`[{"id":1,"title":"Go","author":"","available":1}]`))
	}))
	defer srv.Close()
	books, err := ListBooks(srv.URL)
	if err != nil || len(books) != 1 || books[0].Title != "Go" {
		t.Fatalf("ListBooks = %v, %v", books, err)
	}
}

func TestListBooks404(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()
	_, err := ListBooks(srv.URL)
	if err == nil || !strings.Contains(err.Error(), "404 Not Found") {
		t.Fatalf("err = %v, want chứa 404 Not Found", err)
	}
}

func TestListBooksTimeout(t *testing.T) {
	old := client.Timeout
	client.Timeout = 200 * time.Millisecond
	defer func() { client.Timeout = old }()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select { // ngủ lâu hơn timeout nhưng dừng khi client bỏ đi
		case <-time.After(2 * time.Second):
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	start := time.Now()
	_, err := ListBooks(srv.URL)
	if err == nil || !strings.Contains(err.Error(), "Client.Timeout exceeded") {
		t.Fatalf("err = %v", err)
	}
	if d := time.Since(start); d >= time.Second {
		t.Fatalf("mất %v, want < 1s", d)
	}
}

func TestHealthCtx(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select { // server giả ngủ 3 giây
		case <-time.After(3 * time.Second):
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	start := time.Now()
	err := Health(context.Background(), NewClient(), srv.URL)
	d := time.Since(start)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want DeadlineExceeded", err)
	}
	if d < 1900*time.Millisecond || d > 2500*time.Millisecond {
		t.Fatalf("Health trả lỗi sau %v, want khoảng 2s", d)
	}
	t.Logf("Health trả lỗi sau %v", d.Round(10*time.Millisecond))
}
