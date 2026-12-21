package importer

import (
	"context"
	"sync"
)

// Group là errgroup tự viết: chạy nhiều tác vụ có thể lỗi, tác vụ lỗi đầu tiên huỷ ctx chung
// để các tác vụ còn lại dừng sớm, và Wait trả đúng lỗi đó.
//
// So với golang.org/x/sync/errgroup (đã đọc tài liệu v0.25.0), ba điểm khác biệt:
//  1. errgroup có SetLimit(n) giới hạn số goroutine chạy cùng lúc và Go sẽ chặn khi đầy;
//     Group.Go không bao giờ chặn nên 10.000 nguồn là 10.000 goroutine.
//  2. errgroup có TryGo(f) bool: chỉ chạy khi còn chỗ và báo có chạy hay không; Group không có.
//  3. errgroup.WithContext dùng context.WithCancelCause, nên context.Cause(ctx) trả chính lỗi đầu
//     tiên; Group dùng WithCancel, ctx.Err() chỉ là context.Canceled và người dùng không biết vì sao.
//
// Giống errgroup: zero value dùng được (không huỷ khi lỗi) và Group không dùng lại cho việc khác.
type Group struct {
	cancel  context.CancelFunc // nil với zero value
	wg      sync.WaitGroup
	errOnce sync.Once
	err     error
}

// WithContext trả Group và ctx con của ctx; ctx con bị huỷ khi tác vụ đầu tiên lỗi hoặc khi Wait trả về.
func WithContext(ctx context.Context) (*Group, context.Context) {
	ctx, cancel := context.WithCancel(ctx)
	return &Group{cancel: cancel}, ctx
}

// Go chạy f trong goroutine mới. Lỗi khác nil đầu tiên được ghi lại (Once) rồi mới huỷ ctx,
// để các tác vụ bị huỷ theo (trả context.Canceled) không thể giành chỗ của lỗi gốc.
func (g *Group) Go(f func() error) {
	g.wg.Go(func() {
		if err := f(); err != nil {
			g.errOnce.Do(func() {
				g.err = err
				if g.cancel != nil {
					g.cancel()
				}
			})
		}
	})
}

// Wait chờ mọi tác vụ xong rồi trả lỗi đầu tiên (nil nếu không có). Đọc g.err an toàn vì
// wg.Wait đảm bảo mọi goroutine đã ghi xong (happens-before).
func (g *Group) Wait() error {
	g.wg.Wait()
	if g.cancel != nil {
		g.cancel() // giải phóng tài nguyên của ctx con
	}
	return g.err
}
