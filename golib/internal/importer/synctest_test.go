package importer

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"testing/synctest"
	"time"
)

// Chạy gần như tức thì dù timeout là 5 giây: đồng hồ trong bubble là đồng hồ giả.
func TestFetchTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		start := time.Now() // đồng hồ giả
		_, err := FetchSource(ctx, "kho-c", time.Minute)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("err = %v", err)
		}
		if got := time.Since(start); got != 5*time.Second {
			t.Fatalf("elapsed = %v, want 5s", got)
		}
	})
}

// Lấy 1 phần tử rồi cancel: mọi goroutine của pipeline phải thoát.
func TestPipelineCancelNoLeak(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		var lines []string
		for i := range 1000 {
			lines = append(lines, fmt.Sprintf("%d;B;2000", i))
		}
		out := merge(ctx, parseStage(ctx, gen(ctx, lines...)))
		<-out    // lấy 1 cuốn rồi dừng sớm
		cancel() // mọi goroutine phải thoát
		synctest.Wait()
	})
}

// Go 1.27: synctest.Sleep thay cho cặp time.Sleep + synctest.Wait().
func TestFetchFastSourceSleep(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var got []string
		go func() {
			got, _ = FetchSource(context.Background(), "kho-a", 10*time.Millisecond)
		}()
		synctest.Sleep(10 * time.Millisecond) // = time.Sleep(10ms) + synctest.Wait()
		if len(got) != 1 {
			t.Fatalf("got = %v", got)
		}
	})
}
