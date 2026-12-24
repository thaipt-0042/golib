// Lệnh golib-api chạy HTTP JSON API của GoLib trên PostgreSQL.
//
//	export DATABASE_URL="postgres://golib:secret@localhost:5432/golib?sslmode=disable"
//	go run ./cmd/golib-api            # PostgreSQL (tự chạy migration)
//	go run ./cmd/golib-api -memory    # không cần DB: MemoryStore 3 sách mẫu (Bài 13–14)
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"

	"github.com/thaipt-0042/golib/internal/httpapi"
	"github.com/thaipt-0042/golib/internal/store"
)

func main() {
	addr := flag.String("addr", ":8080", "địa chỉ server public")
	adminAddr := flag.String("admin-addr", "127.0.0.1:9090", "địa chỉ server admin (chỉ máy cục bộ)")
	memory := flag.Bool("memory", false, "dùng MemoryStore thay vì PostgreSQL")
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	slog.SetDefault(logger)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var st store.Store
	if *memory {
		st = httpapi.SampleStore()
	} else {
		dsn := os.Getenv("DATABASE_URL")
		if dsn == "" {
			fmt.Fprintln(os.Stderr, "thiếu biến môi trường DATABASE_URL")
			os.Exit(1)
		}
		db, err := store.OpenDB(ctx, dsn)
		if err != nil {
			fmt.Fprintln(os.Stderr, err) // "ping db: ..."
			os.Exit(1)
		}
		defer db.Close() // chạy SAU khi server đã tắt êm
		if err := store.Migrate(ctx, db); err != nil {
			fmt.Fprintln(os.Stderr, "migrate:", err)
			os.Exit(1)
		}
		st = store.NewPGStore(db) // mọi handler dùng chung một pool
	}

	api := httpapi.New(st, logger, loadKeys())
	public, err := httpapi.Protect(api.Routes())
	if err != nil {
		slog.Error("CSRF", "err", err)
		os.Exit(1)
	}
	if err := serve(ctx, httpapi.NewServer(*addr, public), httpapi.NewServer(*adminAddr, api.AdminOnly())); err != nil {
		slog.Error("server dừng do lỗi", "err", err)
		os.Exit(1)
	}
	slog.Info("đã tắt êm")
}

// serve chạy các server tới khi ctx bị huỷ; một server lỗi thì dừng tất cả.
func serve(ctx context.Context, servers ...*http.Server) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var wg sync.WaitGroup
	errs := make([]error, len(servers))
	for i, s := range servers {
		slog.Info("lắng nghe", "addr", s.Addr)
		wg.Go(func() {
			errs[i] = httpapi.Run(ctx, s)
			cancel()
		})
	}
	wg.Wait()
	return errors.Join(errs...)
}

// loadKeys đọc GOLIB_API_KEYS="k-alice:1,k-bob:2"; không đặt thì dùng bảng mặc định.
func loadKeys() map[string]int {
	env := os.Getenv("GOLIB_API_KEYS")
	if env == "" {
		return httpapi.DefaultKeys
	}
	keys := map[string]int{}
	for _, kv := range strings.Split(env, ",") {
		k, v, ok := strings.Cut(kv, ":")
		if id, err := strconv.Atoi(v); ok && err == nil {
			keys[k] = id
		}
	}
	return keys
}
