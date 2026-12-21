package importer

import (
	"context"
	"sync"

	"github.com/thaipt-0042/golib/internal/catalog"
)

// gen gửi từng dòng vào channel, dừng khi ctx bị huỷ, đóng channel khi xong.
func gen(ctx context.Context, lines ...string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for _, ln := range lines {
			select {
			case out <- ln:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

// parseStage parse từng dòng, bỏ dòng hỏng.
func parseStage(ctx context.Context, in <-chan string) <-chan catalog.Book {
	out := make(chan catalog.Book)
	go func() {
		defer close(out)
		for ln := range in {
			b, err := parseLine(ln)
			if err != nil {
				continue // bỏ dòng hỏng
			}
			select {
			case out <- b:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

// merge gộp (fan-in) nhiều channel thành một.
func merge(ctx context.Context, cs ...<-chan catalog.Book) <-chan catalog.Book {
	out := make(chan catalog.Book)
	var wg sync.WaitGroup
	for _, c := range cs {
		wg.Go(func() {
			for b := range c {
				select {
				case out <- b:
				case <-ctx.Done():
					return
				}
			}
		})
	}
	go func() {
		wg.Wait()
		close(out) // đóng khi mọi nguồn đã xong
	}()
	return out
}

// RunPipeline: gen -> fan-out `stages` giai đoạn parse -> merge; trả các sách hợp lệ.
func RunPipeline(ctx context.Context, stages int, lines ...string) []catalog.Book {
	in := gen(ctx, lines...)
	cs := make([]<-chan catalog.Book, stages)
	for i := range cs {
		cs[i] = parseStage(ctx, in) // fan-out: nhiều giai đoạn cùng đọc in
	}
	var out []catalog.Book
	for b := range merge(ctx, cs...) {
		out = append(out, b)
	}
	return out
}
