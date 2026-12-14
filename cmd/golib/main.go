// Command golib là CLI quản lý thư viện sách GoLib.
//
// Đọc lệnh từ stdin, mỗi dòng một lệnh: list, shelf, borrow <isbn>, return <isbn>, fees, quit.
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

var version = "0.1"

func main() {
	if err := run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "lỗi:", err)
		os.Exit(1)
	}
}

// run chạy vòng lặp menu: đọc lệnh từ in, ghi kết quả ra out.
// Dừng khi gặp quit hoặc hết dữ liệu vào; trả lỗi nếu việc đọc thất bại.
func run(in io.Reader, out io.Writer) error {
	fmt.Fprintln(out, banner(version))

	books := []catalog.Book{
		{ISBN: "9786041000001", Title: "Dế Mèn phiêu lưu ký", Copies: 2, Available: 2},
		{ISBN: "9786041000002", Title: "Số Đỏ", Copies: 1, Available: 0},
		{ISBN: "9786041000003", Title: "Tắt đèn", Copies: 3, Available: 3},
	}

	sc := bufio.NewScanner(in)
loop:
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) == 0 {
			continue // dòng trống
		}
		cmd, args := fields[0], fields[1:]

		switch cmd {
		case "list":
			// Indexed cho (stt từ 1, tên); stt-1 chính là vị trí của sách trong slice.
			for stt, title := range catalog.Indexed(books) {
				b := books[stt-1]
				fmt.Fprintf(out, "%d. %s [%s] còn %d/%d\n", stt, title, b.ISBN, b.Available, b.Copies)
			}
		case "shelf":
			for b := range catalog.OnShelf(books) {
				fmt.Fprintf(out, "%s [%s] còn %d/%d\n", b.Title, b.ISBN, b.Available, b.Copies)
			}
		case "borrow", "return":
			if len(args) == 0 {
				fmt.Fprintf(out, "cách dùng: %s <isbn>\n", cmd)
				continue
			}
			b := findBook(books, args[0])
			switch {
			case b == nil:
				fmt.Fprintln(out, "không tìm thấy:", args[0])
			case cmd == "borrow" && b.Available == 0:
				fmt.Fprintln(out, "hết sách:", b.Title)
			case cmd == "borrow":
				b.Available--
				fmt.Fprintln(out, "đã mượn:", b.Title)
			case b.Available == b.Copies:
				fmt.Fprintln(out, "không có bản nào đang mượn:", b.Title)
			default: // return hợp lệ
				b.Available++
				fmt.Fprintln(out, "đã trả:", b.Title)
			}
		case "fees":
			printFees(out)
		case "quit":
			break loop // break trơn chỉ thoát switch, cần nhãn để thoát for
		default:
			fmt.Fprintf(out, "lệnh không hợp lệ: %q\n", cmd)
		}
	}
	if err := sc.Err(); err != nil {
		return fmt.Errorf("đọc lệnh: %w", err)
	}
	fmt.Fprintln(out, "tạm biệt")
	return nil
}

// findBook trả về con trỏ tới phần tử trong slice có ISBN khớp, hoặc nil nếu không có.
// Trả con trỏ để người gọi sửa thẳng Available của sách trong slice.
func findBook(books []catalog.Book, isbn string) *catalog.Book {
	for i := range books {
		if books[i].ISBN == isbn {
			return &books[i]
		}
	}
	return nil
}

// printFees in bảng phí trễ hạn cho 0, 5, 10, 15, 20, 25 ngày.
func printFees(out io.Writer) {
	for d := range 26 {
		if d%5 != 0 {
			continue
		}
		fmt.Fprintf(out, "%d ngày: %d đ\n", d, catalog.LateFee(d))
	}
}
