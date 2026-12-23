package catalog

import (
	"testing"
	"time"
)

func TestLateFeeByDate(t *testing.T) {
	due := DueDate(time.Date(2026, 10, 8, 9, 0, 0, 0, VN)) // 22/10/2026 09:00
	if want := time.Date(2026, 10, 22, 9, 0, 0, 0, VN); !due.Equal(want) {
		t.Fatalf("DueDate = %v, muốn %v", due, want)
	}

	cases := []struct {
		name     string
		returned time.Time
		days     int
		fee      int
	}{
		{"đúng hạn lúc 20:00 ngày hạn", time.Date(2026, 10, 22, 20, 0, 0, 0, VN), 0, 0},
		{"00:05 ngày hôm sau", time.Date(2026, 10, 23, 0, 5, 0, 0, VN), 1, 5_000},
		{"trễ 3 ngày", time.Date(2026, 10, 25, 9, 0, 0, 0, VN), 3, 15_000},
		{"trễ 30 ngày", time.Date(2026, 11, 21, 9, 0, 0, 0, VN), 30, 100_000},
		{"17:30 UTC ngày hạn là hôm sau ở Việt Nam", time.Date(2026, 10, 22, 17, 30, 0, 0, time.UTC), 1, 5_000},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			days := LateDays(due, c.returned)
			if days != c.days || LateFee(days) != c.fee {
				t.Errorf("trễ %d ngày, phí %d; muốn %d ngày, %d", days, LateFee(days), c.days, c.fee)
			}
		})
	}
}
