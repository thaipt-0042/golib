package httpapi

import (
	"context"
	"crypto/subtle"
	"net/http"
	"time"
)

// statusRecorder ghi lại mã trạng thái để middleware logging đọc được.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// Unwrap cho http.ResponseController tìm được ResponseWriter gốc (Flush, deadline...).
func (r *statusRecorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

// logging ghi một dòng cho mỗi request: method, path, status, duration.
func (a *API) logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: 200}
		next.ServeHTTP(rec, r) // gọi lớp bên trong
		a.log.Info("request", "method", r.Method, "path", r.URL.Path,
			"status", rec.status, "duration", time.Since(start))
	})
}

// recoverer biến panic thành 500 {"error":"internal error"}; server không sập.
func (a *API) recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			v := recover()
			if v == nil {
				return
			}
			if v == http.ErrAbortHandler {
				panic(v) // để server tự huỷ response
			}
			a.log.Error("panic", "value", v, "path", r.URL.Path)
			writeError(w, http.StatusInternalServerError, "internal error")
		}()
		next.ServeHTTP(w, r)
	})
}

// Middleware bọc một handler.
type Middleware func(http.Handler) http.Handler

// Chain(h, m1, m2) = m1(m2(h)): m1 chạy đầu tiên.
func Chain(h http.Handler, mws ...Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

type ctxKey int // kiểu chưa export: không đụng key của package khác

const memberKey ctxKey = 0

// requireKey kiểm X-API-Key (so sánh thời gian hằng) và gắn ID bạn đọc vào context.
func (a *API) requireKey(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := []byte(r.Header.Get("X-API-Key"))
		for key, id := range a.keys {
			if subtle.ConstantTimeCompare(got, []byte(key)) == 1 {
				ctx := context.WithValue(r.Context(), memberKey, id)
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}
		}
		writeError(w, http.StatusUnauthorized, "thiếu hoặc sai X-API-Key")
	})
}

// MemberID lấy ID bạn đọc mà requireKey đã gắn vào context.
func MemberID(ctx context.Context) (int, bool) {
	id, ok := ctx.Value(memberKey).(int)
	return id, ok
}
