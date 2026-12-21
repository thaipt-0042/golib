package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/thaipt-0042/golib/internal/importer"
)

// readSource giả lập đọc một nguồn: in tên rồi ngủ 100ms.
func readSource(src string) {
	fmt.Println("đang nhập", src)
	time.Sleep(100 * time.Millisecond)
}

// importConcurrent (Bài 1 b): mỗi nguồn một goroutine với wg.Go (Go 1.25+).
func importConcurrent(sources []string) {
	var wg sync.WaitGroup
	for _, src := range sources {
		wg.Go(func() { readSource(src) })
	}
	wg.Wait() // chờ cả 3 goroutine
}

// importAddDone (Bài 1 c): cách viết trước Go 1.25.
func importAddDone(sources []string) {
	var wg sync.WaitGroup
	for _, src := range sources {
		wg.Add(1) // trước khi go, không đặt trong goroutine
		go func() {
			defer wg.Done()
			readSource(src)
		}()
	}
	wg.Wait()
}

// runImport: `golib import [--compare] kho-a.csv kho-b.csv ...`
func runImport(args []string) {
	compare := len(args) > 0 && args[0] == "--compare"
	if compare {
		args = args[1:]
		start := time.Now()
		for _, src := range args {
			readSource(src)
		}
		fmt.Println("tuần tự:", time.Since(start).Round(10*time.Millisecond))
		start = time.Now()
		importAddDone(args)
		fmt.Println("đồng thời (Add/Done):", time.Since(start).Round(10*time.Millisecond))
	}
	start := time.Now()
	importConcurrent(args)
	fmt.Println("xong sau", time.Since(start).Round(10*time.Millisecond))
}

// gen (Bài 2 a): gửi từng dòng rồi đóng channel; chỉ bên gửi được close.
func gen(lines ...string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for _, ln := range lines {
			out <- ln // chặn tới khi có người nhận
		}
	}()
	return out
}

// runChannels: `golib channels` — Bài 2 (channel, select, context timeout).
func runChannels() {
	for ln := range gen("1;Go;2015", "2;Rust;2018") { // dừng khi out đóng
		fmt.Println(ln)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	for _, src := range []struct {
		name string
		d    time.Duration
	}{{"kho-a", 50 * time.Millisecond}, {"kho-c", 300 * time.Millisecond}} {
		lines, err := importer.FetchSource(ctx, src.name, src.d)
		if err != nil {
			fmt.Println(err, errors.Is(err, context.DeadlineExceeded))
			continue
		}
		fmt.Println(src.name, "->", lines)
	}

	notify := make(chan string)
	select {
	case msg := <-notify:
		fmt.Println(msg)
	default: // không chặn
		fmt.Println("chưa có thông báo")
	}
}

// runPipeline: `golib pipeline` — Bài 4.
func runPipeline() {
	for _, b := range importer.RunPipeline(context.Background(), 3, "1;Go;2015", "hỏng", "2;Rust;2018", "3;C;1978") {
		fmt.Println(b.Title) // Go, Rust, C theo thứ tự bất kỳ
	}
	start := time.Now()
	err := importer.ImportSources(context.Background(), importer.NewSafeStore(), map[string]time.Duration{
		"kho-a": 10 * time.Millisecond, "kho-b": 20 * time.Millisecond, "kho-c": time.Hour,
	}, "kho-b")
	fmt.Printf("g.Wait(): %v (sau %v)\n", err, time.Since(start).Round(time.Millisecond))
}
