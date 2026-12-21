package importer

import (
	"context"
	"fmt"
	"time"
)

// FetchSource giả lập đọc một nguồn mất thời gian d; dừng sớm khi ctx bị huỷ/hết hạn.
func FetchSource(ctx context.Context, name string, d time.Duration) ([]string, error) {
	select {
	case <-time.After(d): // I/O giả lập xong
		return []string{name + "-1;Go;2015"}, nil
	case <-ctx.Done(): // bị huỷ hoặc hết hạn
		return nil, fmt.Errorf("fetch %s: %w", name, ctx.Err())
	}
}
