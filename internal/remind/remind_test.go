package remind

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

func TestLoop(t *testing.T) {
	// Trong bubble của synctest đồng hồ là giả: 3h01m trôi qua ngay lập tức.
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		calls := 0
		done := make(chan struct{})
		go func() {
			defer close(done)
			Loop(ctx, time.Hour, func() { calls++ })
		}()

		synctest.Sleep(3*time.Hour + time.Minute)
		cancel()
		<-done
		if calls != 3 {
			t.Errorf("check được gọi %d lần, muốn 3", calls)
		}
	})
}

func TestDueSoon(t *testing.T) {
	now := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	cases := []struct {
		name string
		left time.Duration
		want bool
	}{
		{"đã quá hạn", -time.Hour, false},
		{"còn 36 giờ", 36 * time.Hour, true},
		{"còn 72 giờ", 72 * time.Hour, false},
		{"đúng 48 giờ", 48 * time.Hour, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := DueSoon(now.Add(c.left), now, 48*time.Hour); got != c.want {
				t.Errorf("DueSoon = %v, muốn %v", got, c.want)
			}
		})
	}
}
