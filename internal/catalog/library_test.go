package catalog

import (
	"errors"
	"strings"
	"testing"
)

func TestBorrowErrors(t *testing.T) {
	cases := []struct {
		name   string
		setup  func(l *Library) (bookID, memberID int)
		want   error  // nil nghĩa là mượn thành công
		wantIn string // đoạn ngữ cảnh phải có trong thông báo lỗi
	}{
		{
			name: "không có sách",
			setup: func(l *Library) (int, int) {
				return 99, 1
			},
			want:   ErrNotFound,
			wantIn: "book=99",
		},
		{
			name: "hết bản",
			setup: func(l *Library) (int, int) {
				b := l.AddBook(Book{Title: "Số Đỏ", Copies: 1, Available: 0})
				return b.ID, 1
			},
			want:   ErrNoCopies,
			wantIn: "book=1",
		},
		{
			name: "quá giới hạn",
			setup: func(l *Library) (int, int) {
				for range MaxLoans {
					b := l.AddBook(Book{Title: "Go", Copies: 5, Available: 5})
					if err := l.Borrow(b.ID, 1); err != nil {
						t.Fatalf("chuẩn bị: Borrow trả lỗi %v", err)
					}
				}
				extra := l.AddBook(Book{Title: "Rust", Copies: 5, Available: 5})
				return extra.ID, 1
			},
			want:   ErrLimitReached,
			wantIn: "member=1",
		},
		{
			name: "hợp lệ",
			setup: func(l *Library) (int, int) {
				b := l.AddBook(Book{Title: "Tắt đèn", Copies: 3, Available: 3})
				return b.ID, 1
			},
			want: nil,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			l := NewLibrary()
			bookID, memberID := c.setup(l)
			before, _ := l.Book(bookID)
			loansBefore := l.ActiveLoans(memberID)

			err := l.Borrow(bookID, memberID)

			// errors.Is(nil, nil) là true, nên một dòng đủ cho cả ca thành công lẫn ca lỗi.
			if !errors.Is(err, c.want) {
				t.Fatalf("Borrow = %v, muốn errors.Is(err, %v)", err, c.want)
			}
			after, _ := l.Book(bookID)
			if c.want == nil {
				if after.Available != before.Available-1 || l.ActiveLoans(memberID) != loansBefore+1 {
					t.Errorf("mượn thành công nhưng trạng thái không đổi đúng: %d -> %d bản, %d -> %d phiếu",
						before.Available, after.Available, loansBefore, l.ActiveLoans(memberID))
				}
				return
			}
			// Từ chối thì không đổi gì, và lỗi vẫn mang ngữ cảnh do %w bọc.
			if after != before || l.ActiveLoans(memberID) != loansBefore {
				t.Errorf("bị từ chối nhưng trạng thái đã đổi")
			}
			if !strings.Contains(err.Error(), c.wantIn) {
				t.Errorf("lỗi %q thiếu ngữ cảnh %q", err, c.wantIn)
			}
			if err == c.want {
				t.Errorf("lỗi trả về là sentinel trơn, chưa bọc ngữ cảnh bằng %%w")
			}
		})
	}
}
