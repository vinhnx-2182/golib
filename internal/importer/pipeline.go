package importer

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

// Pipeline chạy gen -> workers × parseStage (fan-out) -> merge (fan-in) và trả kênh sách đã parse
// (dòng hỏng bị bỏ). Thứ tự ra không theo thứ tự vào vì các stage chạy song song.
// Người nhận có thể bỏ dở bất cứ lúc nào bằng cách huỷ ctx: mọi goroutine của pipeline sẽ thoát.
func Pipeline(ctx context.Context, lines []string, workers int) <-chan catalog.Book {
	in := gen(ctx, lines...)
	stages := make([]<-chan catalog.Book, max(workers, 1))
	for i := range stages {
		stages[i] = parseStage(ctx, in) // cả các stage cùng đọc một kênh in: mỗi dòng đúng một stage nhận
	}
	return merge(ctx, stages...)
}

// gen gửi từng dòng ra kênh và đóng kênh khi hết, hoặc thoát sớm khi ctx bị huỷ.
func gen(ctx context.Context, lines ...string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for _, l := range lines {
			select {
			case out <- l:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

// parseStage parse từng dòng của in, bỏ dòng hỏng, gửi sách ra kênh kết quả.
// Nhánh ctx.Done() là bắt buộc: thiếu nó, khi không còn ai nhận, goroutine kẹt mãi ở out <- b (rò goroutine).
func parseStage(ctx context.Context, in <-chan string) <-chan catalog.Book {
	out := make(chan catalog.Book)
	go func() {
		defer close(out)
		for line := range in {
			b, err := parseLine(line)
			if err != nil {
				continue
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

// merge gộp nhiều kênh vào một (fan-in): mỗi kênh vào một goroutine chuyển tiếp; kênh ra chỉ đóng
// sau khi mọi goroutine chuyển tiếp xong (wg.Wait trong một goroutine riêng).
func merge[T any](ctx context.Context, cs ...<-chan T) <-chan T {
	out := make(chan T)
	var wg sync.WaitGroup
	for _, c := range cs {
		wg.Go(func() {
			for v := range c {
				select {
				case out <- v:
				case <-ctx.Done():
					return
				}
			}
		})
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}

// ErrChecksum là lỗi giả lập khi một nguồn bị hỏng dữ liệu.
var ErrChecksum = errors.New("checksum mismatch")

// Source là một nguồn dữ liệu giả lập: mất Delay để tải, rồi hoặc lỗi Err, hoặc cho ra Lines.
type Source struct {
	Name  string
	Delay time.Duration
	Err   error
	Lines []string
}

// Fetch giả lập tải một nguồn mất d. Hết hạn hoặc bị huỷ trước đó thì trả lỗi bọc ctx.Err() bằng %w,
// nên errors.Is(err, context.DeadlineExceeded) vẫn đúng.
func Fetch(ctx context.Context, name string, d time.Duration) (string, error) {
	t := time.NewTimer(d)
	defer t.Stop() // giải phóng timer khi thoát sớm vì ctx
	select {
	case <-t.C:
		return "dữ liệu từ " + name, nil
	case <-ctx.Done():
		return "", fmt.Errorf("fetch %s: %w", name, ctx.Err())
	}
}

// ImportSources nhập các nguồn đồng thời bằng Group, mỗi nguồn đẩy sách vào st. Nguồn lỗi đầu tiên
// huỷ ctx nên nguồn còn lại (ví dụ nguồn chậm 1 giờ) dừng ngay; trả lỗi của nguồn đó, dạng "<tên>: <lỗi>".
func ImportSources(ctx context.Context, st *SafeStore, sources []Source) error {
	g, ctx := WithContext(ctx)
	for _, src := range sources {
		g.Go(func() error {
			if _, err := Fetch(ctx, src.Name, src.Delay); err != nil {
				return err
			}
			if src.Err != nil {
				return fmt.Errorf("%s: %w", src.Name, src.Err)
			}
			for _, line := range src.Lines {
				if b, err := parseLine(line); err == nil { // bỏ dòng hỏng như Pipeline
					st.Add(b)
				}
			}
			return nil
		})
	}
	return g.Wait()
}
