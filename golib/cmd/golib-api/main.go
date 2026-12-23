// Lệnh golib-api chạy HTTP JSON API của GoLib.
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"

	"github.com/thaipt-0042/golib/internal/httpapi"
)

func main() {
	addr := flag.String("addr", ":8080", "địa chỉ server public")
	adminAddr := flag.String("admin-addr", "127.0.0.1:9090", "địa chỉ server admin (chỉ máy cục bộ)")
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	slog.SetDefault(logger)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	api := httpapi.New(httpapi.SampleStore(), logger, loadKeys())
	public, err := httpapi.Protect(api.Routes()) // chống CSRF (Bài 12)
	if err != nil {
		slog.Error("CSRF", "err", err)
		os.Exit(1)
	}
	servers := []*http.Server{
		httpapi.NewServer(*addr, public),
		httpapi.NewServer(*adminAddr, api.AdminOnly()),
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var wg sync.WaitGroup
	errs := make([]error, len(servers))
	for i, s := range servers {
		slog.Info("lắng nghe", "addr", s.Addr)
		wg.Go(func() {
			errs[i] = httpapi.Run(ctx, s)
			cancel() // một server lỗi (ví dụ cổng bận) thì dừng cả hai
		})
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		slog.Error("server dừng do lỗi", "err", err)
		os.Exit(1)
	}
	slog.Info("đã tắt êm")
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
