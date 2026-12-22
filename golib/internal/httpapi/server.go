// Package httpapi là lớp HTTP JSON của GoLib.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/thaipt-0042/golib/internal/catalog"
	"github.com/thaipt-0042/golib/internal/store"
)

// TrustedOrigin là origin của trang quản trị được phép gửi request cross-origin.
const TrustedOrigin = "https://admin.golib.example"

func health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	io.WriteString(w, `{"status":"ok"}`) // mặc định 200 OK
}

// writeJSON: helper dùng chung cho mọi handler.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status) // header phải đặt TRƯỚC dòng này
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("ghi JSON", "err", err)
	}
}

// bookJSON là dạng sách trả ra API (chỉ các trường cần cho danh sách).
type bookJSON struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Author    string `json:"author"`
	Available int    `json:"available"`
}

func toJSON(books []catalog.Book) []bookJSON {
	out := make([]bookJSON, 0, len(books)) // rỗng -> [] thay vì null
	for _, b := range books {
		out = append(out, bookJSON{b.ID, b.Title, b.Author, b.Available})
	}
	return out
}

// booksHandler là kiểu tự định nghĩa thoả http.Handler.
type booksHandler struct {
	store store.BookReader
}

func (h booksHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, toJSON(h.store.List()))
}

// NewMux đăng ký route trên một mux riêng (không dùng DefaultServeMux).
func NewMux(s store.BookReader) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health)
	mux.Handle("GET /books", booksHandler{store: s})
	mux.HandleFunc("GET /debug/slow", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(3 * time.Second) // route tạm để thử tắt êm
		io.WriteString(w, "done\n")
	})
	return mux
}

// MountReload thêm POST /admin/reload: nạp lại catalog bằng hàm reload.
func MountReload(mux *http.ServeMux, reload func() (int, error)) {
	mux.HandleFunc("POST /admin/reload", func(w http.ResponseWriter, r *http.Request) {
		n, err := reload()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]int{"reloaded": n})
	})
}

// Protect bọc handler bằng http.CrossOriginProtection (chống CSRF),
// tin cậy TrustedOrigin. GET/HEAD/OPTIONS luôn được cho qua.
func Protect(h http.Handler) (http.Handler, error) {
	cop := http.NewCrossOriginProtection()
	if err := cop.AddTrustedOrigin(TrustedOrigin); err != nil {
		return nil, err
	}
	return cop.Handler(h), nil
}

// NewServer đặt đủ các timeout và giới hạn header.
func NewServer(addr string, h http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,  // chống Slowloris
		ReadTimeout:       10 * time.Second, // đọc cả header + body
		WriteTimeout:      15 * time.Second, // tới khi ghi xong response
		IdleTimeout:       60 * time.Second, // giữ kết nối keep-alive
		MaxHeaderBytes:    1 << 20,          // 1 MB
	}
}

// Run chạy srv tới khi ctx bị huỷ rồi tắt êm trong tối đa 10 giây.
func Run(ctx context.Context, srv *http.Server) error {
	errCh := make(chan error, 1)
	go func() { errCh <- srv.ListenAndServe() }()

	select {
	case err := <-errCh:
		return err // ví dụ: bind: address already in use
	case <-ctx.Done():
	}
	shCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shCtx); err != nil {
		return err // hết 10 giây mà request vẫn chưa xong
	}
	if err := <-errCh; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
