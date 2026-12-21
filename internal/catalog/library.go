package catalog

import (
	"fmt"
	"time"
)

// Library giữ sách và phiếu mượn trong bộ nhớ, đủ để áp dụng quy tắc mượn sách (hồ sơ mục 2.5).
// Không an toàn khi dùng đồng thời. Nằm trong catalog vì catalog không được import store (tránh vòng).
type Library struct {
	books      map[int]Book
	loans      []Loan
	nextBookID int
	nextLoanID int
}

// NewLibrary tạo thư viện rỗng; ID sách và ID phiếu mượn đều bắt đầu từ 1.
func NewLibrary() *Library {
	return &Library{books: make(map[int]Book), nextBookID: 1, nextLoanID: 1}
}

// AddBook lưu sách mới, gán ID tăng dần và trả sách đã có ID.
func (l *Library) AddBook(b Book) Book {
	b.ID = l.nextBookID
	l.nextBookID++
	l.books[b.ID] = b
	return b
}

// Book trả sách theo ID; ok == false khi không có.
func (l *Library) Book(id int) (b Book, ok bool) {
	b, ok = l.books[id]
	return b, ok
}

// ActiveLoans đếm số sách bạn đọc memberID đang mượn (phiếu chưa trả).
func (l *Library) ActiveLoans(memberID int) int {
	n := 0
	for _, ln := range l.loans {
		if ln.MemberID == memberID && !ln.IsReturned() {
			n++
		}
	}
	return n
}

// Borrow cho bạn đọc memberID mượn sách bookID. Khi từ chối, trả *LoanError bọc một sentinel:
// ErrNotFound (không có sách), ErrNoCopies (hết bản), ErrLimitReached (đủ MaxLoans cuốn).
// Người gọi phân loại bằng errors.Is (loại lỗi) hoặc errors.AsType[*LoanError] (sách/bạn đọc nào).
// Từ chối thì không đổi gì trong thư viện.
func (l *Library) Borrow(bookID, memberID int) error {
	fail := func(err error) error {
		return &LoanError{Op: "borrow", MemberID: memberID, BookID: bookID, Err: err}
	}
	b, ok := l.books[bookID]
	if !ok {
		return fail(ErrNotFound)
	}
	if !b.IsAvailable() {
		return fail(ErrNoCopies)
	}
	if n := l.ActiveLoans(memberID); n >= MaxLoans {
		return fail(ErrLimitReached)
	}

	b.Borrow()
	l.books[bookID] = b // map giữ bản sao, phải ghi lại để lưu thay đổi
	now := time.Now()
	l.loans = append(l.loans, Loan{
		ID: l.nextLoanID, BookID: bookID, MemberID: memberID,
		BorrowedAt: now, DueAt: now.AddDate(0, 0, LoanDays),
	})
	l.nextLoanID++
	return nil
}

// Return ghi nhận bạn đọc memberID trả sách bookID: đóng phiếu mượn đang mở và tăng lại số bản trên kệ.
// Lỗi trả về là *LoanError bọc ErrNotFound khi không có sách hoặc bạn đọc không đang mượn sách đó.
func (l *Library) Return(bookID, memberID int) error {
	fail := func(err error) error {
		return &LoanError{Op: "return", MemberID: memberID, BookID: bookID, Err: err}
	}
	b, ok := l.books[bookID]
	if !ok {
		return fail(ErrNotFound)
	}
	for i := range l.loans {
		ln := &l.loans[i] // con trỏ vào phần tử slice để MarkReturned sửa đúng phiếu
		if ln.BookID == bookID && ln.MemberID == memberID && !ln.IsReturned() {
			ln.MarkReturned(time.Now())
			b.Return()
			l.books[bookID] = b
			return nil
		}
	}
	return fail(fmt.Errorf("no active loan: %w", ErrNotFound))
}
