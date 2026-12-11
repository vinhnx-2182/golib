package catalog

// NewIDGen trả về hàm sinh ID tăng dần, bắt đầu từ start.
// Mỗi bộ sinh giữ biến next riêng nhờ closure.
func NewIDGen(start int) func() int {
	next := start
	return func() int {
		id := next
		next++
		return id
	}
}

// Borrow giảm số bản còn trên kệ đi một; trả false (và không đổi gì) khi đã hết.
func Borrow(available *int) bool {
	if *available <= 0 {
		return false
	}
	*available--
	return true
}

// Return tăng số bản còn trên kệ, không vượt quá tổng số bản copies.
func Return(available *int, copies int) {
	if *available < copies {
		*available++
	}
}

// BorrowByValue giống Borrow nhưng nhận bản sao của số bản, nên không ảnh hưởng biến của người gọi.
// Chỉ có ở đây để so sánh truyền tham trị với truyền con trỏ.
func BorrowByValue(available int) bool {
	if available <= 0 {
		return false
	}
	available--
	return true
}
