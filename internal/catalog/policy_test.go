package catalog

import "testing"

func TestApply(t *testing.T) {
	cases := []struct {
		name string
		rule FeeRule
		days []int
		want int
	}{
		{"chuẩn 1, 3, 30 ngày", StandardRule, []int{1, 3, 30}, 120_000},
		{"VIP 1, 3, 30 ngày", VIPRule, []int{1, 3, 30}, 48_000},
		{"miễn phí 1, 3, 30 ngày", FreeRule, []int{1, 3, 30}, 0},
		{"không có khoản nào", StandardRule, nil, 0},
		{"ngày âm không tính", StandardRule, []int{-5, 2}, 10_000},
		{"hàm ẩn danh tại chỗ", func(d int) int { return d * 10 }, []int{1, 3}, 40},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := apply(c.rule, c.days...); got != c.want {
				t.Errorf("apply(%v) = %d, want %d", c.days, got, c.want)
			}
		})
	}
}

func TestPerDay(t *testing.T) {
	rule := PerDay(2_000, 40_000)
	for _, c := range []struct{ days, want int }{{0, 0}, {1, 2_000}, {20, 40_000}, {21, 40_000}} {
		if got := rule(c.days); got != c.want {
			t.Errorf("PerDay(2000, 40000)(%d) = %d, want %d", c.days, got, c.want)
		}
	}
}
