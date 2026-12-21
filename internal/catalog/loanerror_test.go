package catalog

import (
	"errors"
	"fmt"
	"testing"
)

// Cùng một lỗi bọc hai lớp (LoanError rồi fmt.Errorf) phải phân loại được bằng cả hai cách:
// errors.Is theo loại lỗi và errors.AsType theo ngữ cảnh (BookID, MemberID, Op).
func TestLoanErrorIsAndAs(t *testing.T) {
	l := NewLibrary()
	l.AddBook(Book{Title: "Dế Mèn", Copies: 1, Available: 1})
	empty := l.AddBook(Book{Title: "Số Đỏ", Copies: 1, Available: 0})

	err := fmt.Errorf("cli: %w", l.Borrow(empty.ID, 7)) // lớp 1: *LoanError, lớp 2: cli

	if !errors.Is(err, ErrNoCopies) {
		t.Errorf("errors.Is(err, ErrNoCopies) = false; err = %v", err)
	}
	if errors.Is(err, ErrNotFound) {
		t.Errorf("errors.Is(err, ErrNotFound) = true, muốn false")
	}
	le, ok := errors.AsType[*LoanError](err)
	if !ok {
		t.Fatalf("errors.AsType[*LoanError] không tìm thấy trong %v", err)
	}
	if le.BookID != empty.ID || le.MemberID != 7 || le.Op != "borrow" {
		t.Errorf("LoanError = %+v, muốn Op=borrow BookID=%d MemberID=7", le, empty.ID)
	}
}

func TestLibraryReturn(t *testing.T) {
	l := NewLibrary()
	b := l.AddBook(Book{Title: "Go", Copies: 2, Available: 2})
	if err := l.Borrow(b.ID, 1); err != nil {
		t.Fatal(err)
	}

	t.Run("không đang mượn: ErrNotFound kèm ngữ cảnh", func(t *testing.T) {
		err := l.Return(b.ID, 2)
		le, ok := errors.AsType[*LoanError](err)
		if !errors.Is(err, ErrNotFound) || !ok || le.Op != "return" || le.MemberID != 2 {
			t.Errorf("Return = %v, muốn *LoanError{return, member 2} bọc ErrNotFound", err)
		}
	})
	t.Run("sách không tồn tại", func(t *testing.T) {
		if err := l.Return(99, 1); !errors.Is(err, ErrNotFound) {
			t.Errorf("Return = %v, muốn ErrNotFound", err)
		}
	})
	t.Run("trả đúng: tăng lại Available, đóng phiếu, trả lần hai bị từ chối", func(t *testing.T) {
		if err := l.Return(b.ID, 1); err != nil {
			t.Fatalf("Return = %v, muốn nil", err)
		}
		if got, _ := l.Book(b.ID); got.Available != 2 {
			t.Errorf("Available = %d, muốn 2", got.Available)
		}
		if n := l.ActiveLoans(1); n != 0 {
			t.Errorf("ActiveLoans = %d, muốn 0", n)
		}
		if err := l.Return(b.ID, 1); !errors.Is(err, ErrNotFound) {
			t.Errorf("trả lần hai = %v, muốn ErrNotFound", err)
		}
	})
}
