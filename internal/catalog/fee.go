package catalog

// LateFee tính phí trễ hạn theo chính sách chuẩn: 5.000 đ/ngày, tối đa 100.000 đ.
// Số ngày không dương (trả đúng hạn hoặc sớm) thì không mất phí.
func LateFee(daysLate int) int {
	return StandardRule(daysLate)
}

// TotalFine cộng các khoản phí; không truyền gì thì bằng 0.
func TotalFine(fees ...int) int {
	total := 0
	for _, f := range fees {
		total += f
	}
	return total
}

// FeeInfo trả về phí trễ hạn và cho biết phí đó có bị chặn ở mức trần hay không.
func FeeInfo(daysLate int) (fee int, capped bool) {
	if daysLate > 0 {
		capped = daysLate*LateFeePerDay > MaxLateFee
	}
	fee = LateFee(daysLate)
	return
}
