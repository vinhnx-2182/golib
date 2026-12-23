package main

import (
	"strings"
	"testing"
	"time"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

// fixNow cố định đồng hồ của CLI ở 09:30 ngày 01/12/2026 (giờ Việt Nam) trong một test.
func fixNow(t *testing.T) {
	t.Helper()
	old := now
	now = func() time.Time { return time.Date(2026, 12, 1, 9, 30, 0, 0, catalog.VN) }
	t.Cleanup(func() { now = old })
}

func TestRunLoanDates(t *testing.T) {
	fixNow(t)
	got := runIn(t, sampleDir(t), strings.Join([]string{
		"borrow 1 --date 2026-10-08",
		"return 1 --date 2026-13-01",
		"overdue",
		"return 1 --date 2026-10-25",
		"overdue",
		"borrow 1 --date",
	}, "\n")+"\n")

	want := strings.Join([]string{
		"GoLib v0.1",
		"đã mượn: Dế Mèn phiêu lưu ký",
		"phiếu #1: mượn 08/10/2026 00:00, hạn trả 22/10/2026",
		`lỗi: parsing time "2026-13-01": month out of range`,
		"phiếu #1: Dế Mèn phiêu lưu ký, hạn trả 22/10/2026, trễ 40 ngày",
		"đã trả: Dế Mèn phiêu lưu ký",
		"phiếu #1: trả 25/10/2026 00:00, trễ 3 ngày, phí 15000 đ",
		"không có phiếu quá hạn",
		"cách dùng: borrow <isbn|id> [--date YYYY-MM-DD]",
		"tạm biệt",
	}, "\n") + "\n"
	if got != want {
		t.Errorf("output sai\n got:\n%s\nwant:\n%s", got, want)
	}
}
