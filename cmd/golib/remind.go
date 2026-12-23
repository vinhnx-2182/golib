package main

import (
	"bufio"
	"context"
	"io"
	"log/slog"
	"time"

	"github.com/vinhnx-2182/golib/internal/catalog"
	"github.com/vinhnx-2182/golib/internal/remind"
)

// remindWithin là khoảng trước hạn trả mà CLI bắt đầu nhắc.
const remindWithin = 48 * time.Hour

// startReminder chạy remind.Loop ở goroutine riêng và trả channel báo "đến lúc kiểm tra".
// Goroutine này không đụng vào shop: nó chỉ gửi tín hiệu để vòng lặp menu tự kiểm tra,
// nên không cần mutex. every == 0 thì trả nil channel (select không bao giờ nhận được).
func startReminder(ctx context.Context, every time.Duration) <-chan struct{} {
	if every == 0 {
		return nil
	}
	ticks := make(chan struct{})
	go remind.Loop(ctx, every, func() {
		select {
		case ticks <- struct{}{}:
		case <-ctx.Done():
		}
	})
	return ticks
}

// remindDue ghi log các phiếu chưa trả sắp đến hạn. Cả ngày hạn vẫn là đúng hạn (xem
// catalog.LateDays), nên mốc so sánh là 00:00 ngày hôm sau theo giờ Việt Nam.
func (s *shop) remindDue() {
	for _, loan := range s.loans {
		y, m, d := loan.DueAt.In(catalog.VN).Date()
		deadline := time.Date(y, m, d+1, 0, 0, 0, 0, catalog.VN)
		if loan.IsReturned() || !remind.DueSoon(deadline, now(), remindWithin) {
			continue
		}
		b, _ := s.st.Get(loan.BookID)
		slog.Info("sắp đến hạn", "phiếu", loan.ID, "sách", b.Title, "hạn", loan.DueAt.Format(dateFormat))
	}
}

// readLines đọc in ở goroutine riêng, để vòng lặp menu vừa chờ lệnh vừa nhận được Ctrl+C và
// tín hiệu nhắc hạn. Khi lines đóng, errc chứa lỗi đọc (nil nếu hết dữ liệu bình thường).
func readLines(ctx context.Context, in io.Reader) (lines <-chan string, errc <-chan error) {
	out := make(chan string)
	errs := make(chan error, 1)
	go func() {
		defer close(out)
		sc := bufio.NewScanner(in)
		for sc.Scan() {
			select {
			case out <- sc.Text():
			case <-ctx.Done():
				return
			}
		}
		errs <- sc.Err()
	}()
	return out, errs
}
