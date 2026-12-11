package catalog

// FeeRule là một chính sách phí: nhận số ngày trễ, trả về phí (đồng).
type FeeRule func(daysLate int) int

// PerDay tạo chính sách tính rate đồng mỗi ngày trễ, tối đa limit đồng.
// Số ngày không dương thì không mất phí.
func PerDay(rate, limit int) FeeRule {
	return func(daysLate int) int {
		if daysLate <= 0 {
			return 0
		}
		return min(daysLate*rate, limit)
	}
}

// Các chính sách có sẵn.
var (
	StandardRule = PerDay(LateFeePerDay, MaxLateFee)
	VIPRule      = PerDay(2_000, 40_000)
	FreeRule     = FeeRule(func(int) int { return 0 })
)

// apply cộng phí của từng khoản trễ hạn theo chính sách rule.
func apply(rule FeeRule, days ...int) int {
	total := 0
	for _, d := range days {
		total += rule(d)
	}
	return total
}
