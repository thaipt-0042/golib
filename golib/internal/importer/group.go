package importer

import (
	"context"
	"sync"
)

// Group là errgroup tự viết: chạy nhiều hàm, giữ lỗi đầu tiên và huỷ ctx chung.
//
// So với golang.org/x/sync/errgroup:
//  1. errgroup.Group dùng được ở zero value (var g errgroup.Group); Group này
//     phải tạo qua WithContext vì cần cancel.
//  2. errgroup có SetLimit/TryGo để giới hạn số goroutine chạy cùng lúc; ở đây không có.
//  3. errgroup huỷ ctx bằng context.WithCancelCause, nên context.Cause(ctx) trả
//     đúng lỗi đầu tiên; ở đây ctx.Err() chỉ là context.Canceled.
type Group struct {
	wg     sync.WaitGroup
	once   sync.Once
	err    error
	cancel context.CancelFunc
}

// WithContext tạo Group và ctx con bị huỷ khi có lỗi đầu tiên hoặc khi Wait xong.
func WithContext(ctx context.Context) (*Group, context.Context) {
	ctx, cancel := context.WithCancel(ctx)
	return &Group{cancel: cancel}, ctx
}

// Go chạy f trong goroutine mới.
func (g *Group) Go(f func() error) {
	g.wg.Go(func() {
		if err := f(); err != nil {
			g.once.Do(func() { // chỉ giữ lỗi đầu tiên
				g.err = err
				g.cancel() // huỷ các goroutine còn lại
			})
		}
	})
}

// Wait chờ mọi goroutine và trả lỗi đầu tiên (nếu có).
func (g *Group) Wait() error {
	g.wg.Wait()
	g.cancel() // giải phóng tài nguyên của context
	return g.err
}
