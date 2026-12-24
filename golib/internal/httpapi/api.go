package httpapi

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/thaipt-0042/golib/internal/catalog"
	"github.com/thaipt-0042/golib/internal/store"
)

// API giữ Store, logger và bảng API key -> ID bạn đọc.
type API struct {
	store  store.Store
	log    *slog.Logger
	keys   map[string]int
	decode func(w http.ResponseWriter, r *http.Request, dst any) error // v1 hoặc v2
}

// New tạo API (đọc JSON bằng encoding/json v1).
func New(s store.Store, log *slog.Logger, keys map[string]int) *API {
	return &API{store: s, log: log, keys: keys, decode: decodeJSON}
}

// UseJSONv2 chuyển bộ đọc body sang encoding/json/v2 (Bài 4).
func (a *API) UseJSONv2() *API {
	a.decode = decodeJSONv2
	return a
}

// DefaultKeys là bảng key dùng trong bài tập.
var DefaultKeys = map[string]int{"k-alice": 1, "k-bob": 2}

// Routes dựng router dùng http.ServeMux (Go 1.22+).
func (a *API) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", a.health)
	mux.HandleFunc("GET /books", a.listBooks)
	mux.HandleFunc("GET /books/{id}", a.getBook)
	mux.Handle("POST /books", a.requireKey(http.HandlerFunc(a.createBook)))
	mux.Handle("POST /loans", a.requireKey(http.HandlerFunc(a.createLoan)))
	mux.HandleFunc("POST /events", a.postEvent)
	mux.Handle("POST /books/import", a.requireKey(http.HandlerFunc(a.importBooksHandler)))
	mux.HandleFunc("GET /debug/panic", func(w http.ResponseWriter, r *http.Request) { panic("boom") })
	mux.Handle("/admin/", http.StripPrefix("/admin", a.adminRoutes()))
	return Chain(mux, a.logging, a.recoverer)
}

// adminRoutes là mux con, cả nhóm cần API key.
func (a *API) adminRoutes() http.Handler {
	admin := http.NewServeMux()
	admin.HandleFunc("GET /stats", a.stats)
	admin.HandleFunc("DELETE /books/{id}", a.deleteBook)
	return a.requireKey(admin)
}

// AdminOnly là handler cho server admin riêng (127.0.0.1:9090): /stats, /books/{id}.
func (a *API) AdminOnly() http.Handler {
	return Chain(a.adminRoutes(), a.logging, a.recoverer)
}

// ChiRoutes là cùng bộ route viết bằng chi v5, dùng lại handler và middleware.
func (a *API) ChiRoutes() http.Handler {
	r := chi.NewRouter()
	r.Use(a.logging, a.recoverer)
	r.Get("/health", a.health)
	r.Get("/books", a.listBooks)
	r.Get("/books/{id}", a.getBook) // getBook vẫn dùng r.PathValue: chi v5 có gọi SetPathValue
	r.Get("/debug/panic", func(w http.ResponseWriter, r *http.Request) { panic("boom") })
	r.Group(func(r chi.Router) {
		r.Use(a.requireKey) // chỉ nhóm này cần API key
		r.Post("/books", a.createBook)
		r.Post("/loans", a.createLoan)
		r.Post("/books/import", a.importBooksHandler)
	})
	r.Post("/events", a.postEvent)
	r.Mount("/admin", http.StripPrefix("/admin", a.adminRoutes()))
	return r
}

// health: store có DB (Pinger) thì ping trong 1 giây; DB không phản hồi -> 503.
func (a *API) health(w http.ResponseWriter, r *http.Request) {
	p, ok := a.store.(store.Pinger)
	if !ok {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), time.Second)
	defer cancel()
	if err := p.Ping(ctx); err != nil {
		a.log.Warn("ping db", "err", err)
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "degraded", "db": "down"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "db": "up"})
}

func (a *API) listBooks(w http.ResponseWriter, r *http.Request) {
	books, err := a.store.ListBooks(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, toJSON(books))
}

// bookID đọc {id} và kiểm là số nguyên dương.
func bookID(r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	return id, err == nil && id > 0
}

func (a *API) getBook(w http.ResponseWriter, r *http.Request) {
	id, ok := bookID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "id phải là số dương")
		return // luôn return sau khi đã ghi lỗi
	}
	b, err := a.store.GetBook(r.Context(), id)
	switch {
	case errors.Is(err, catalog.ErrNotFound):
		writeError(w, http.StatusNotFound, "không tìm thấy sách")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "internal error")
	default:
		writeJSON(w, http.StatusOK, b)
	}
}

func (a *API) createBook(w http.ResponseWriter, r *http.Request) {
	var in createBookReq
	if err := a.decode(w, r, &in); err != nil {
		writeErr(w, err) // apiError -> status của nó, khác -> 500
		return
	}
	if errs := in.validate(); len(errs) > 0 {
		writeJSON(w, http.StatusUnprocessableEntity, errorBody{Error: "dữ liệu không hợp lệ", Fields: errs})
		return
	}
	b, err := a.store.AddBook(r.Context(), in.toBook())
	switch {
	case errors.Is(err, catalog.ErrDuplicate):
		writeError(w, http.StatusConflict, "trùng ISBN")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "internal error")
	default:
		w.Header().Set("Location", fmt.Sprintf("/books/%d", b.ID))
		writeJSON(w, http.StatusCreated, b)
	}
}

func (a *API) createLoan(w http.ResponseWriter, r *http.Request) {
	memberID, ok := MemberID(r.Context()) // do requireKey gắn vào
	if !ok {
		writeError(w, http.StatusUnauthorized, "missing member")
		return
	}
	var in struct {
		BookID int   `json:"book_id"`
		Date   *Date `json:"date,omitempty"` // tuỳ chọn: ngày mượn YYYY-MM-DD
	}
	if err := a.decode(w, r, &in); err != nil {
		writeErr(w, err)
		return
	}
	ctx := r.Context()
	if in.Date != nil {
		ctx = store.WithNow(ctx, time.Time(*in.Date))
	}
	loan, err := a.store.Borrow(ctx, in.BookID, memberID)
	switch {
	case errors.Is(err, catalog.ErrNotFound):
		writeError(w, http.StatusNotFound, "không tìm thấy sách")
	case errors.Is(err, catalog.ErrNoCopies), errors.Is(err, catalog.ErrLimitReached):
		writeError(w, http.StatusConflict, err.Error())
	case err != nil:
		writeError(w, http.StatusInternalServerError, "internal error")
	default:
		writeJSON(w, http.StatusCreated, toLoanJSON(loan))
	}
}

func (a *API) stats(w http.ResponseWriter, r *http.Request) {
	books, err := a.store.ListBooks(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	copies, avail := 0, 0
	for _, b := range books {
		copies += b.Copies
		avail += b.Available
	}
	writeJSON(w, http.StatusOK, map[string]int{"books": len(books), "copies": copies, "available": avail})
}

func (a *API) deleteBook(w http.ResponseWriter, r *http.Request) {
	id, ok := bookID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "id phải là số dương")
		return
	}
	switch err := a.store.DeleteBook(r.Context(), id); {
	case errors.Is(err, store.ErrInUse):
		writeError(w, http.StatusConflict, "sách còn phiếu mượn")
	case errors.Is(err, catalog.ErrNotFound):
		writeError(w, http.StatusNotFound, "không tìm thấy sách")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "internal error")
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// SampleStore trả MemoryStore nạp sẵn 3 sách (ID 1–3).
func SampleStore() *store.MemoryStore {
	s := store.NewMemoryStore()
	for _, b := range []catalog.Book{
		{ISBN: "9786041000001", Title: "Dế Mèn phiêu lưu ký", Author: "Tô Hoài", Year: 1941, Copies: 2, Available: 2},
		{ISBN: "9786041000002", Title: "Vũ trụ", Author: "Carl Sagan", Year: 2020, Genre: catalog.Science, Copies: 1, Available: 1},
		{ISBN: "9786041000005", Title: "The Go Programming Language", Author: "Donovan, Kernighan", Year: 2015, Genre: catalog.Tech, Copies: 3, Available: 3},
	} {
		s.Add(b)
	}
	return s
}
