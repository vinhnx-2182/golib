// Package remind nhắc hạn trả sách theo chu kỳ.
package remind

import (
	"context"
	"time"
)

// Loop gọi check sau mỗi khoảng every cho tới khi ctx bị huỷ. every phải lớn hơn 0.
func Loop(ctx context.Context, every time.Duration, check func()) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			check()
		}
	}
}

// DueSoon cho biết hạn due còn lại không quá within tính từ now. Đã quá hạn thì trả false:
// đó là việc của lệnh overdue, không phải "sắp đến hạn".
func DueSoon(due, now time.Time, within time.Duration) bool {
	left := due.Sub(now)
	return left >= 0 && left <= within
}
