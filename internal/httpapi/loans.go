package httpapi

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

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
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeErrorJSON(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	loan, err := a.borrow(in.BookID, memberID)
	if err != nil {
		a.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, loan)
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
	now := time.Now()
	loan := catalog.Loan{
		ID: len(a.loans) + 1, BookID: bookID, MemberID: memberID,
		BorrowedAt: now, DueAt: catalog.DueDate(now),
	}
	a.loans = append(a.loans, loan)
	return loan, nil
}
