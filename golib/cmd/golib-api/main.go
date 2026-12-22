// Lệnh golib-api chạy HTTP JSON API của GoLib.
package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/thaipt-0042/golib/internal/httpapi"
	"github.com/thaipt-0042/golib/internal/store"
)

func main() {
	addr := flag.String("addr", ":8080", "địa chỉ lắng nghe")
	dataFile := flag.String("data", "data/books.csv", "file catalog (Bài 10)")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM) // Ctrl+C hoặc docker stop
	defer stop()

	st := store.NewMemoryStore()
	reload := func() (int, error) { // nạp lại catalog từ file
		books, err := store.LoadFile(*dataFile)
		if err != nil {
			return 0, err
		}
		st.Replace(books)
		return len(books), nil
	}
	if n, err := reload(); err != nil {
		slog.Error("nạp catalog", "err", err)
		os.Exit(1)
	} else {
		slog.Info("đã nạp catalog", "file", *dataFile, "books", n)
	}

	mux := httpapi.NewMux(st)
	httpapi.MountReload(mux, reload)
	h, err := httpapi.Protect(mux)
	if err != nil {
		slog.Error("CSRF", "err", err)
		os.Exit(1)
	}
	srv := httpapi.NewServer(*addr, h)
	slog.Info("golib-api lắng nghe", "addr", *addr)
	if err := httpapi.Run(ctx, srv); err != nil {
		slog.Error("server dừng do lỗi", "err", err)
		os.Exit(1)
	}
	slog.Info("đã tắt êm")
}
