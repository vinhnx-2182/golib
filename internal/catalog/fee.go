package catalog

// LateFee tính phí trễ hạn theo chính sách chuẩn: 5.000 đ/ngày, tối đa 100.000 đ.
// Số ngày không dương (trả đúng hạn hoặc sớm) thì không mất phí.
func LateFee(daysLate int) int {
	switch fee := daysLate * LateFeePerDay; {
	case daysLate <= 0:
		return 0
	case fee > MaxLateFee:
		return MaxLateFee
	default:
		return fee
	}
}

// TotalLateFee cộng phí trễ hạn của nhiều phiếu mượn, mỗi phần tử là số ngày trễ của một phiếu.
// Phiếu trả đúng hạn (số ngày không dương) được bỏ qua.
func TotalLateFee(days ...int) int {
	total := 0
	for _, d := range days {
		if d <= 0 {
			continue
		}
		total += LateFee(d)
	}
	return total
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
