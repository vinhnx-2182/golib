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
	loan, err := a.Store.Borrow(r.Context(), in.BookID, memberID, a.now())
	if err != nil {
		a.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toLoanJSON(loan))
}
