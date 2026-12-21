// Command golib là CLI quản lý thư viện sách GoLib.
//
// Đọc lệnh từ stdin, mỗi dòng một lệnh: list, shelf, titles, newest, report, borrow <isbn>,
// return <isbn>, member <id>, lend <bookID> <memberID>, validate, import [nguồn...], importtime <nguồn>...,
// gen, fetch, pipeline, sources, trap, fees, demo, describe, tech, quit.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/vinhnx-2182/golib/internal/catalog"
	"github.com/vinhnx-2182/golib/internal/store"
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

	// Repo là nguồn dữ liệu chính; isbns giữ thứ tự hiển thị vì map không có thứ tự.
	bookRepo := store.NewRepo[string, catalog.Book]()
	var isbns []string
	for _, b := range []catalog.Book{
		{ID: 1, ISBN: "9786041000001", Title: "Dế Mèn phiêu lưu ký", Author: "Tô Hoài", Year: 1941, Genre: catalog.Fiction, Copies: 2, Available: 2},
		{ID: 2, ISBN: "9786041000002", Title: "Số Đỏ", Author: "Vũ Trọng Phụng", Year: 1936, Genre: catalog.Fiction, Copies: 1, Available: 0},
		{ID: 3, ISBN: "9786041000003", Title: "Vũ trụ", Author: "Stephen Hawking", Year: 2001, Genre: catalog.Science, Copies: 3, Available: 3},
		{ID: 4, ISBN: "9786041000004", Title: "Việt sử ký", Author: "Ngô Sĩ Liên", Year: 1479, Genre: catalog.History, Copies: 1, Available: 1},
		{ID: 5, ISBN: "9786041000005", Title: "Go", Author: "Alan Donovan", Year: 2015, Genre: catalog.Tech, Copies: 2, Available: 2},
	} {
		bookRepo.Put(b.ISBN, b)
		isbns = append(isbns, b.ISBN)
	}
	// books dựng lại slice theo thứ tự isbns từ trạng thái hiện tại của bookRepo.
	books := func() []catalog.Book {
		return catalog.Map(isbns, func(isbn string) catalog.Book {
			b, _ := bookRepo.Get(isbn)
			return b
		})
	}

	memberRepo := store.NewRepo[int, catalog.Member]()
	memberRepo.Put(1, catalog.Member{
		ID: 1, Name: "Nguyễn Văn An", Email: "an@example.com",
		JoinedAt: time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
	})

	// lib phục vụ lệnh lend (Bài 8): sách có ID 1, 2, 3 do AddBook cấp, theo thứ tự của books().
	lib := catalog.NewLibrary()
	for _, b := range books() {
		lib.AddBook(b)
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
			all := books()
			for stt, title := range catalog.Indexed(all) {
				b := all[stt-1]
				fmt.Fprintf(out, "%d. %s [%s] còn %d/%d\n", stt, title, b.ISBN, b.Available, b.Copies)
			}
		case "shelf":
			for b := range catalog.OnShelf(books()) {
				fmt.Fprintf(out, "%s [%s] còn %d/%d\n", b.Title, b.ISBN, b.Available, b.Copies)
			}
		case "titles":
			onShelf := catalog.Filter(books(), func(b catalog.Book) bool { return b.Available > 0 })
			for _, title := range catalog.Map(onShelf, func(b catalog.Book) string { return b.Title }) {
				fmt.Fprintln(out, title)
			}
		case "newest":
			all := books()
			newest, ok := catalog.MaxOf(catalog.Map(all, func(b catalog.Book) int { return b.Year }))
			if !ok {
				fmt.Fprintln(out, "chưa có sách")
				continue
			}
			for _, b := range catalog.Filter(all, func(b catalog.Book) bool { return b.Year == newest }) {
				fmt.Fprintf(out, "mới nhất: %s (%d)\n", b.Title, b.Year)
			}
		case "report":
			// Dựng Catalog từ trạng thái hiện tại của kho để thống kê theo thể loại.
			cat := catalog.NewCatalog()
			for _, b := range books() {
				if err := cat.Add(b); err != nil {
					fmt.Fprintln(out, "lỗi:", err)
				}
			}
			for _, line := range catalog.GenreReport(cat.CountByGenre()) {
				fmt.Fprintln(out, line)
			}
		case "member":
			if len(args) == 0 {
				fmt.Fprintln(out, "cách dùng: member <id>")
				continue
			}
			id, err := strconv.Atoi(args[0])
			if err != nil {
				fmt.Fprintf(out, "id không hợp lệ: %q\n", args[0])
				continue
			}
			if m, ok := memberRepo.Get(id); ok {
				fmt.Fprintf(out, "bạn đọc #%d: %s <%s>\n", m.ID, m.Name, m.Email)
			} else {
				fmt.Fprintln(out, "không tìm thấy bạn đọc:", id)
			}
		case "borrow", "return":
			if len(args) == 0 {
				fmt.Fprintf(out, "cách dùng: %s <isbn>\n", cmd)
				continue
			}
			b, found := bookRepo.Get(args[0])
			switch {
			case !found:
				fmt.Fprintln(out, "không tìm thấy:", args[0])
			case cmd == "borrow" && b.Available == 0:
				fmt.Fprintln(out, "hết sách:", b.Title)
			case cmd == "borrow":
				b.Available--
				bookRepo.Put(b.ISBN, b) // Get trả bản sao, phải Put lại để lưu thay đổi
				fmt.Fprintln(out, "đã mượn:", b.Title)
			case b.Available == b.Copies:
				fmt.Fprintln(out, "không có bản nào đang mượn:", b.Title)
			default: // return hợp lệ
				b.Available++
				bookRepo.Put(b.ISBN, b)
				fmt.Fprintln(out, "đã trả:", b.Title)
			}
		case "lend":
			if len(args) != 2 {
				fmt.Fprintln(out, "cách dùng: lend <bookID> <memberID>")
				continue
			}
			bookID, err1 := strconv.Atoi(args[0])
			memberID, err2 := strconv.Atoi(args[1])
			if err := errors.Join(err1, err2); err != nil {
				fmt.Fprintln(out, "ID không hợp lệ:", strings.Join(args, " "))
				continue
			}
			if err := lib.Borrow(bookID, memberID); err != nil {
				fmt.Fprintln(out, lendFailure(fmt.Errorf("cli: %w", err)))
			} else {
				fmt.Fprintf(out, "Đã mượn sách book=%d cho bạn đọc %d\n", bookID, memberID)
			}
		case "trap":
			demoTrap(out)
		case "validate":
			demoValidate(out)
		case "import":
			if len(args) == 0 {
				demoImport(out) // Bài 8: nhập 3 dòng ISBN;Title, recover dòng hỏng
			} else {
				importAdd(out, args) // Bài 9: mỗi nguồn một goroutine
			}
		case "importtime":
			if len(args) == 0 {
				fmt.Fprintln(out, "cách dùng: importtime <nguồn>...")
				continue
			}
			demoTimeImport(out, args)
		case "gen":
			demoGen(out)
		case "fetch":
			demoFetch(out)
		case "pipeline":
			demoPipeline(out)
		case "sources":
			demoSources(out)
		case "fees":
			printFees(out)
		case "tech":
			demoTech(out)
		case "demo":
			demoBook(out)
		case "describe":
			demoDescribe(out)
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

// demoBook là bài tập method (Bài 7): mượn một sách ba lần để thấy pointer receiver sửa được
// Available, rồi in sách bằng String và một Genre ngoài khoảng.
func demoBook(out io.Writer) {
	b := catalog.Book{
		ID: 1, ISBN: "9786041000004", Title: "Lập trình Go", Year: 2024,
		Genre: catalog.Tech, Copies: 2, Available: 2,
	}
	for range 3 {
		fmt.Fprintln(out, b.Borrow())
	}
	fmt.Fprintln(out, b)
	fmt.Fprintln(out, catalog.Genre(9))
}

// demoDescribe là bài tập type switch và embedding (Bài 7): Describe sáu giá trị khác kiểu,
// rồi mượn một EBook để thấy method và trường của Book được promote.
func demoDescribe(out io.Writer) {
	eb := catalog.EBook{
		Book: catalog.Book{
			ID: 2, Title: "Lập trình Go", Year: 2024, Genre: catalog.Tech, Copies: 2, Available: 2,
		},
		FileSizeMB: 12,
	}
	for _, v := range []any{42, "Go", catalog.Tech, 3.14, nil, eb} {
		fmt.Fprintln(out, catalog.Describe(v))
	}
	eb.Borrow()
	fmt.Fprintln(out, "Available sau Borrow:", eb.Available)
}

// demoTech là bài tập Tầng B (Bài 7): nạp sách vào MemoryStore, lọc sách Tech còn trên kệ
// rồi dùng generic method Shelf.Map lấy tiêu đề ([]string) và năm ([]int).
func demoTech(out io.Writer) {
	s := store.NewMemoryStore()
	for _, b := range []catalog.Book{
		{Title: "Go", Year: 2015, Genre: catalog.Tech, Copies: 1, Available: 1},
		{Title: "Số Đỏ", Year: 1936, Genre: catalog.Fiction, Copies: 1, Available: 1},
		{Title: "Rust", Year: 2018, Genre: catalog.Tech, Copies: 2, Available: 1},
		{Title: "SQL", Year: 2012, Genre: catalog.Tech, Copies: 1, Available: 0},
	} {
		s.Add(b)
	}
	tech := Shelf(s.List()).Filter(func(b catalog.Book) bool {
		return b.Genre == catalog.Tech && b.IsAvailable()
	})
	fmt.Fprintln(out, tech.Map(func(b catalog.Book) string { return b.Title }), tech.Map(func(b catalog.Book) int { return b.Year }))
	fmt.Fprintln(out, store.Report(s))
}

// demoValidate là bài tập errors.Join (Bài 8): Validate một sách sai ba trường (in đủ ba dòng lỗi
// rồi lấy lỗi trường đầu tiên bằng errors.AsType) và một sách hợp lệ (Validate() == nil).
func demoValidate(out io.Writer) {
	bad := catalog.Book{ISBN: "123", Title: "", Copies: 2, Available: 5}
	err := bad.Validate()
	fmt.Fprintln(out, err)
	if first, ok := catalog.FirstValidationError(err); ok {
		fmt.Fprintln(out, "lỗi đầu tiên ở trường", first.Field)
	}

	good := catalog.Book{ISBN: "9786041234567", Title: "Go", Copies: 2, Available: 2}
	fmt.Fprintln(out, "Validate() == nil:", good.Validate() == nil)
}

// demoImport là bài tập defer/panic/recover (Bài 8): nhập ba dòng "ISBN;Title", trong đó một dòng
// hỏng làm parseLine panic; safeParse biến panic thành error nên hai dòng còn lại vẫn nhập được.
func demoImport(out io.Writer) {
	lines := []string{"9786041234567;Go", "bad-line", "9786049876543;Rust"}
	books, errs := importLines(lines)
	fmt.Fprintf(out, "nhập %d/%d dòng, %d lỗi\n", len(books), len(lines), len(errs))
	for _, err := range errs {
		fmt.Fprintln(out, "lỗi:", err)
	}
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
