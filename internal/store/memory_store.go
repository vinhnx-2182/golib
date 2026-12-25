package store

import (
	"context"
	"fmt"
	"time"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

// Các method dưới đây làm *MemoryStore thoả Store, để test API không cần database.
// Khác PGStore: không có bảng bạn đọc nên Borrow nhận mọi memberID.
var _ Store = (*MemoryStore)(nil)

func (s *MemoryStore) Ping(context.Context) error { return nil }

func (s *MemoryStore) AddBook(_ context.Context, b catalog.Book) (catalog.Book, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.isbns()[b.ISBN] {
		return catalog.Book{}, fmt.Errorf("%w: %s", catalog.ErrDuplicate, b.ISBN)
	}
	return s.add(b), nil
}

func (s *MemoryStore) ImportBooks(_ context.Context, books []catalog.Book) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := firstDuplicate(books, s.isbns()); err != nil {
		return err
	}
	for _, b := range books {
		s.add(b)
	}
	return nil
}

// isbns trả tập ISBN đang có. Người gọi phải giữ mu.
func (s *MemoryStore) isbns() map[string]bool {
	set := make(map[string]bool, len(s.books))
	for _, b := range s.books {
		set[b.ISBN] = true
	}
	return set
}

func (s *MemoryStore) GetBook(_ context.Context, id int) (catalog.Book, error) {
	b, ok := s.Get(id)
	if !ok {
		return catalog.Book{}, catalog.ErrNotFound
	}
	return b, nil
}

func (s *MemoryStore) ListBooks(context.Context) ([]catalog.Book, error) { return s.List(), nil }

func (s *MemoryStore) DeleteBook(_ context.Context, id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.books[id]; !ok {
		return catalog.ErrNotFound
	}
	for _, l := range s.loans {
		if l.BookID == id {
			return catalog.ErrHasLoans
		}
	}
	delete(s.books, id)
	return nil
}

func (s *MemoryStore) Stats(context.Context) (Stats, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	st := Stats{Books: len(s.books), Loans: len(s.loans)}
	for _, b := range s.books {
		st.Available += b.Available
	}
	return st, nil
}

func (s *MemoryStore) Borrow(_ context.Context, bookID, memberID int, at time.Time) (catalog.Loan, error) {
	fail := func(err error) (catalog.Loan, error) {
		return catalog.Loan{}, &catalog.LoanError{Op: "borrow", MemberID: memberID, BookID: bookID, Err: err}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	b, ok := s.books[bookID]
	if !ok {
		return fail(catalog.ErrNotFound)
	}
	if !b.IsAvailable() {
		return fail(catalog.ErrNoCopies)
	}
	active := 0
	for _, l := range s.loans {
		if l.MemberID == memberID && !l.IsReturned() {
			active++
		}
	}
	if active >= catalog.MaxLoans {
		return fail(catalog.ErrLimitReached)
	}

	b.Borrow()
	s.books[bookID] = b
	loan := catalog.Loan{
		ID: len(s.loans) + 1, BookID: bookID, MemberID: memberID,
		BorrowedAt: at, DueAt: catalog.DueDate(at),
	}
	s.loans = append(s.loans, loan)
	return loan, nil
}
