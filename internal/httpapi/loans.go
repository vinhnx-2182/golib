package httpapi

import (
	"net/http"
	"time"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

// LoanJSON là phiếu mượn mà API trả ra. returned_at chỉ có khi sách đã trả: con trỏ nil thì omitempty bỏ khoá.
type LoanJSON struct {
	ID         int        `json:"id"`
	BookID     int        `json:"book_id"`
	MemberID   int        `json:"member_id"`
	BorrowedAt time.Time  `json:"borrowed_at"`
	DueAt      Date       `json:"due_at"`
	ReturnedAt *time.Time `json:"returned_at,omitempty"`
}

func toLoanJSON(l catalog.Loan) LoanJSON {
	return LoanJSON{
		ID: l.ID, BookID: l.BookID, MemberID: l.MemberID,
		BorrowedAt: l.BorrowedAt, DueAt: Date{l.DueAt}, ReturnedAt: l.ReturnedAt,
	}
}

// createLoan cho bạn đọc sở hữu API key mượn sách book_id.
func (a *API) createLoan(w http.ResponseWriter, r *http.Request) {
	memberID, ok := MemberID(r.Context())
	if !ok { // route quên bọc requireKey
		writeErrorJSON(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var in struct {
		BookID int `json:"book_id"`
	}
	if err := decodeJSON(w, r, &in); err != nil {
		badJSON(w, err)
		return
	}
	loan, err := a.borrow(in.BookID, memberID)
	if err != nil {
		a.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toLoanJSON(loan))
}

// borrow áp dụng quy tắc mượn như catalog.Library.Borrow, nhưng trên Store.
// Trả ErrNotFound, ErrNoCopies hoặc ErrLimitReached; khi đó không đổi gì.
func (a *API) borrow(bookID, memberID int) (catalog.Loan, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	b, ok := a.Store.Get(bookID)
	if !ok {
		return catalog.Loan{}, catalog.ErrNotFound
	}
	if !b.IsAvailable() {
		return catalog.Loan{}, catalog.ErrNoCopies
	}
	active := 0
	for _, l := range a.loans {
		if l.MemberID == memberID && !l.IsReturned() {
			active++
		}
	}
	if active >= catalog.MaxLoans {
		return catalog.Loan{}, catalog.ErrLimitReached
	}

	b.Borrow()
	a.Store.Update(b)
	now := a.now()
	loan := catalog.Loan{
		ID: len(a.loans) + 1, BookID: bookID, MemberID: memberID,
		BorrowedAt: now, DueAt: catalog.DueDate(now),
	}
	a.loans = append(a.loans, loan)
	return loan, nil
}
