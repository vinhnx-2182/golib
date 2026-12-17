package catalog

import "time"

// Loan là một phiếu mượn sách.
type Loan struct {
	ID, BookID, MemberID int
	BorrowedAt, DueAt    time.Time
	ReturnedAt           *time.Time // nil = chưa trả
}

// IsReturned cho biết phiếu đã được trả chưa.
func (l Loan) IsReturned() bool {
	return l.ReturnedAt != nil
}

// MarkReturned ghi nhận thời điểm trả. Pointer receiver vì phải sửa phiếu của người gọi.
func (l *Loan) MarkReturned(t time.Time) {
	l.ReturnedAt = &t
}
