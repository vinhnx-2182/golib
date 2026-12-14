package catalog

import "testing"

func TestLateFee(t *testing.T) {
	cases := []struct {
		days int
		want int
	}{
		{-1, 0},
		{0, 0},
		{1, 5_000},
		{3, 15_000},
		{20, 100_000},
		{21, 100_000},
		{30, 100_000},
	}
	for _, c := range cases {
		if got := LateFee(c.days); got != c.want {
			t.Errorf("LateFee(%d) = %d, want %d", c.days, got, c.want)
		}
	}
}

func TestLateFeeSwitch(t *testing.T) {
	cases := []struct {
		name string
		days int
		want int
	}{
		{"trả sớm 3 ngày", -3, 0},
		{"đúng hạn", 0, 0},
		{"trễ 1 ngày", 1, 5_000},
		{"trễ 19 ngày", 19, 95_000},
		{"trễ 20 ngày chạm trần", 20, 100_000},
		{"trễ 45 ngày bị chặn trần", 45, 100_000},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := LateFee(c.days); got != c.want {
				t.Errorf("LateFee(%d) = %d, want %d", c.days, got, c.want)
			}
		})
	}
}

func TestTotalLateFee(t *testing.T) {
	cases := []struct {
		name string
		days []int
		want int
	}{
		{"không có phiếu", nil, 0},
		{"bỏ qua phiếu đúng hạn", []int{0, 2, -1, 30}, 110_000},
		{"toàn phiếu đúng hạn", []int{0, -5}, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := TotalLateFee(c.days...); got != c.want {
				t.Errorf("TotalLateFee(%v) = %d, want %d", c.days, got, c.want)
			}
		})
	}
}

func TestTotalFine(t *testing.T) {
	if got := TotalFine(); got != 0 {
		t.Errorf("TotalFine() = %d, want 0", got)
	}
	if got := TotalFine(5_000, 15_000); got != 20_000 {
		t.Errorf("TotalFine(5000, 15000) = %d, want 20000", got)
	}
	fees := []int{5_000, 15_000, 100_000}
	if got := TotalFine(fees...); got != 120_000 {
		t.Errorf("TotalFine(fees...) = %d, want 120000", got)
	}
}

func TestFeeInfo(t *testing.T) {
	cases := []struct {
		days       int
		wantFee    int
		wantCapped bool
	}{
		{0, 0, false},
		{3, 15_000, false},
		{20, 100_000, false},
		{25, 100_000, true},
	}
	for _, c := range cases {
		fee, capped := FeeInfo(c.days)
		if fee != c.wantFee || capped != c.wantCapped {
			t.Errorf("FeeInfo(%d) = (%d, %v), want (%d, %v)", c.days, fee, capped, c.wantFee, c.wantCapped)
		}
	}
}
