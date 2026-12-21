package main

import (
	"errors"
	"fmt"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

// borrowMessage ánh xạ lỗi của Library.Borrow sang câu thông báo tiếng Việt cho người dùng CLI.
// Dùng errors.Is (không so sánh chuỗi, không dùng ==) vì lỗi đã được bọc bằng %w.
func borrowMessage(err error) string {
	switch {
	case errors.Is(err, catalog.ErrNotFound):
		return "Không tìm thấy sách"
	case errors.Is(err, catalog.ErrNoCopies):
		return "Sách đã hết bản"
	case errors.Is(err, catalog.ErrLimitReached):
		return fmt.Sprintf("Đã mượn tối đa %d cuốn", catalog.MaxLoans)
	default:
		return "Lỗi không xác định: " + err.Error()
	}
}

// lendFailure dựng dòng báo lỗi cho người dùng từ lỗi đã bọc nhiều lớp (cli: %w -> *LoanError -> sentinel):
// errors.AsType lấy ngữ cảnh (thao tác, sách, bạn đọc), borrowMessage (errors.Is) cho câu tiếng Việt.
func lendFailure(err error) string {
	if le, ok := errors.AsType[*catalog.LoanError](err); ok {
		return fmt.Sprintf("thao tác %s sách book=%d (bạn đọc %d) thất bại: %s",
			le.Op, le.BookID, le.MemberID, borrowMessage(err))
	}
	return borrowMessage(err)
}
