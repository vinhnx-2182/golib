package catalog

import (
	"errors"
	"testing"
	"time"
)

func TestGenre(t *testing.T) {
	tests := []struct {
		g     Genre
		str   string
		valid bool
	}{
		{Fiction, "Fiction", true},
		{Science, "Science", true},
		{History, "History", true},
		{Tech, "Tech", true},
		{Genre(9), "Genre(9)", false},
		{Genre(-1), "Genre(-1)", false},
	}
	for _, tt := range tests {
		t.Run(tt.str, func(t *testing.T) {
			if got := tt.g.String(); got != tt.str {
				t.Errorf("String() = %q, want %q", got, tt.str)
			}
			if got := tt.g.Valid(); got != tt.valid {
				t.Errorf("Valid() = %v, want %v", got, tt.valid)
			}
		})
	}
}

func TestGenreText(t *testing.T) {
	for _, g := range []Genre{Fiction, Science, History, Tech} {
		text, err := g.MarshalText()
		if err != nil {
			t.Fatal(err)
		}
		var got Genre
		if err := got.UnmarshalText(text); err != nil || got != g {
			t.Errorf("%v -> %s -> %v, %v", g, text, got, err)
		}
	}
	if _, err := Genre(9).MarshalText(); err == nil {
		t.Error("Genre(9).MarshalText() không lỗi")
	}
	for _, s := range []string{"", "Tech", "novel"} {
		g := History
		err := g.UnmarshalText([]byte(s))
		if _, ok := errors.AsType[*ValidationError](err); !ok || g != History {
			t.Errorf("UnmarshalText(%q) = %v, g = %v; muốn *ValidationError và g không đổi", s, err, g)
		}
	}
}

func TestBookMethods(t *testing.T) {
	b := Book{ID: 1, Title: "Lập trình Go", Year: 2024, Genre: Tech, Copies: 2, Available: 2}

	if !b.IsAvailable() {
		t.Error("IsAvailable() = false, want true")
	}
	if got, want := b.Label(), "Lập trình Go (2024)"; got != want {
		t.Errorf("Label() = %q, want %q", got, want)
	}

	// Borrow có pointer receiver: lần 1, 2 thành công, lần 3 hết bản.
	for i, want := range []bool{true, true, false} {
		if got := b.Borrow(); got != want {
			t.Errorf("Borrow lần %d = %v, want %v", i+1, got, want)
		}
	}
	if b.IsAvailable() {
		t.Error("sau 3 lần Borrow, IsAvailable() = true, want false")
	}
	if got, want := b.String(), "#1 Lập trình Go (2024) [Tech] 0/2"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}

	t.Run("Return không vượt Copies", func(t *testing.T) {
		for range 5 {
			b.Return()
		}
		if b.Available != b.Copies {
			t.Errorf("Available = %d, want %d", b.Available, b.Copies)
		}
	})
}

func TestLoan(t *testing.T) {
	borrowed := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	l := Loan{ID: 1, BookID: 1, MemberID: 1, BorrowedAt: borrowed, DueAt: borrowed.AddDate(0, 0, LoanDays)}

	if l.IsReturned() {
		t.Fatal("phiếu mới: IsReturned() = true, want false")
	}
	returned := borrowed.AddDate(0, 0, 10)
	l.MarkReturned(returned)
	if !l.IsReturned() {
		t.Fatal("sau MarkReturned: IsReturned() = false, want true")
	}
	if !l.ReturnedAt.Equal(returned) {
		t.Errorf("ReturnedAt = %v, want %v", l.ReturnedAt, returned)
	}
}
