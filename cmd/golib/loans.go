package main

import (
	"fmt"
	"io"
	"strconv"
	"time"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

// now là đồng hồ của CLI; test thay bằng giờ cố định.
var now = time.Now

const (
	dateFormat     = "02/01/2006"
	dateTimeFormat = dateFormat + " 15:04"
)

// lookup tìm sách theo ISBN, không thấy thì thử coi key là ID.
func (s *shop) lookup(key string) (catalog.Book, bool) {
	if b, ok := s.find(key); ok {
		return b, true
	}
	id, err := strconv.Atoi(key)
	if err != nil {
		return catalog.Book{}, false
	}
	return s.st.Get(id)
}

// parseLoanArgs đọc "<isbn|id> [--date YYYY-MM-DD]"; không có --date thì lấy giờ hiện tại.
func parseLoanArgs(cmd string, args []string) (key string, at time.Time, err error) {
	switch {
	case len(args) == 1:
		return args[0], now().In(catalog.VN), nil
	case len(args) == 3 && args[1] == "--date":
		at, err = time.ParseInLocation(time.DateOnly, args[2], catalog.VN)
		if err != nil {
			return "", time.Time{}, fmt.Errorf("lỗi: %w", err)
		}
		return args[0], at, nil
	}
	return "", time.Time{}, fmt.Errorf("cách dùng: %s <isbn|id> [--date YYYY-MM-DD]", cmd)
}

// borrowOrReturn xử lý lệnh borrow và return. Đầu vào sai thì chỉ báo lỗi, không đổi dữ liệu.
func (s *shop) borrowOrReturn(out io.Writer, cmd string, args []string) {
	key, at, err := parseLoanArgs(cmd, args)
	if err != nil {
		fmt.Fprintln(out, err)
		return
	}
	b, ok := s.lookup(key)
	if !ok {
		fmt.Fprintln(out, "không tìm thấy:", key)
		return
	}
	if cmd == "borrow" {
		s.borrow(out, b, at)
	} else {
		s.giveBack(out, b, at)
	}
}

func (s *shop) borrow(out io.Writer, b catalog.Book, at time.Time) {
	if !b.Borrow() {
		fmt.Fprintln(out, "hết sách:", b.Title)
		return
	}
	s.st.Update(b) // Get trả bản sao, phải Update để lưu thay đổi
	loan := catalog.Loan{ID: len(s.loans) + 1, BookID: b.ID, BorrowedAt: at, DueAt: catalog.DueDate(at)}
	s.loans = append(s.loans, loan)
	fmt.Fprintln(out, "đã mượn:", b.Title)
	fmt.Fprintf(out, "phiếu #%d: mượn %s, hạn trả %s\n",
		loan.ID, loan.BorrowedAt.Format(dateTimeFormat), loan.DueAt.Format(dateFormat))
}

// giveBack đóng phiếu mở cũ nhất của sách và tính phí trễ. Phiếu chỉ nằm trong bộ nhớ, nên sách
// mượn từ lần chạy trước (Available < Copies mà không có phiếu) vẫn trả được, không tính phí.
func (s *shop) giveBack(out io.Writer, b catalog.Book, at time.Time) {
	if b.Available >= b.Copies {
		fmt.Fprintln(out, "không có bản nào đang mượn:", b.Title)
		return
	}
	b.Return()
	s.st.Update(b)
	fmt.Fprintln(out, "đã trả:", b.Title)
	for i := range s.loans {
		loan := &s.loans[i]
		if loan.BookID != b.ID || loan.IsReturned() {
			continue
		}
		loan.MarkReturned(at)
		days := catalog.LateDays(loan.DueAt, at)
		fmt.Fprintf(out, "phiếu #%d: trả %s, trễ %d ngày, phí %d đ\n",
			loan.ID, at.Format(dateTimeFormat), days, catalog.LateFee(days))
		return
	}
}

// overdue liệt kê phiếu chưa trả đã quá hạn tính đến hôm nay.
func (s *shop) overdue(out io.Writer) {
	today, found := now(), false
	for _, loan := range s.loans {
		days := catalog.LateDays(loan.DueAt, today)
		if loan.IsReturned() || days == 0 {
			continue
		}
		b, _ := s.st.Get(loan.BookID)
		fmt.Fprintf(out, "phiếu #%d: %s, hạn trả %s, trễ %d ngày\n",
			loan.ID, b.Title, loan.DueAt.Format(dateFormat), days)
		found = true
	}
	if !found {
		fmt.Fprintln(out, "không có phiếu quá hạn")
	}
}
