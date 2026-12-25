package catalog

import (
	"errors"
	"fmt"
)

// Lỗi nghiệp vụ (sentinel error). Người gọi so sánh bằng errors.Is, không so sánh chuỗi;
// nơi trả lỗi bọc chúng bằng %w kèm ngữ cảnh nên errors.Is vẫn nhận ra dù đã bị bọc.
var (
	ErrNotFound     = errors.New("not found")           // không có sách (hoặc bạn đọc) với ID đó
	ErrNoCopies     = errors.New("no copies available") // sách còn trong kho nhưng Available == 0
	ErrLimitReached = errors.New("loan limit reached")  // bạn đọc đang mượn đủ MaxLoans cuốn
	ErrHasLoans     = errors.New("book has loans")      // không xoá được sách đã có phiếu mượn
)

// LoanError là lỗi của một thao tác mượn/trả, mang thêm ngữ cảnh có cấu trúc: thao tác nào,
// bạn đọc nào, sách nào. Err là nguyên nhân (thường là một sentinel ở trên).
// Dùng pointer receiver nên người gọi lấy bằng errors.AsType[*LoanError].
type LoanError struct {
	Op       string // "borrow" hoặc "return"
	MemberID int
	BookID   int
	Err      error
}

func (e *LoanError) Error() string {
	return fmt.Sprintf("%s member=%d book=%d: %v", e.Op, e.MemberID, e.BookID, e.Err)
}

// Unwrap để errors.Is/As đi xuyên qua LoanError tới nguyên nhân bên trong.
func (e *LoanError) Unwrap() error { return e.Err }
