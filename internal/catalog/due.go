package catalog

import (
	"time"
	_ "time/tzdata" // nhúng dữ liệu múi giờ để binary chạy được trên máy không cài Go (nhất là Windows)
)

// VN là múi giờ Việt Nam; hạn trả và số ngày trễ tính theo ngày lịch ở múi giờ này.
var VN = mustLoadLocation("Asia/Ho_Chi_Minh")

func mustLoadLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err) // chỉ xảy ra khi tên sai, vì tzdata đã được nhúng
	}
	return loc
}

// DueDate trả hạn trả của phiếu mượn lúc borrowedAt: sau LoanDays ngày, theo lịch Việt Nam.
func DueDate(borrowedAt time.Time) time.Time {
	return borrowedAt.In(VN).AddDate(0, 0, LoanDays)
}

// LateDays trả số ngày lịch Việt Nam mà returnedAt đi sau ngày hạn due; đúng hạn hoặc sớm thì 0.
// Giờ trong ngày không tính: trả 23:59 ngày hạn vẫn đúng hạn, 00:05 hôm sau là trễ 1 ngày.
func LateDays(due, returnedAt time.Time) int {
	// Đưa hai ngày lịch về 00:00 UTC rồi trừ: UTC không có DST nên mỗi ngày đúng 24 giờ.
	// Truncate(24*time.Hour) không dùng được vì nó cắt theo ngày UTC, không theo ngày Việt Nam.
	day := func(t time.Time) time.Time {
		y, m, d := t.In(VN).Date()
		return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	}
	return max(0, int(day(returnedAt).Sub(day(due))/(24*time.Hour)))
}
