package store

import (
	"context"
	"time"
)

type nowKey struct{}

// WithNow gắn "thời điểm hiện tại" vào ctx (ví dụ ngày mượn do client gửi).
func WithNow(ctx context.Context, t time.Time) context.Context {
	return context.WithValue(ctx, nowKey{}, t)
}

// Now trả thời điểm gắn bằng WithNow, không có thì time.Now().
func Now(ctx context.Context) time.Time {
	if t, ok := ctx.Value(nowKey{}).(time.Time); ok {
		return t
	}
	return time.Now()
}
