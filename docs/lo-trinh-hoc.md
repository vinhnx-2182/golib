# Lộ trình học Go – Theo dõi tiến độ

> Khóa: Golang – Nền tảng Lập trình Go. Bối cảnh: [Hồ sơ Mini-project GoLib](ho-so-mini-project-golib.md)
>
> Repo nộp bài: https://github.com/vinhnx-2182/golib
>
> Học xong mục nào thì đổi `[ ]` thành `[x]`.

## Chuẩn bị

- [x] Bước 1 – Đọc Hồ sơ Mini-project GoLib
- [x] Bước 2 – Cài Go 1.27, VS Code + extension Go (gopls), Git, curl, Docker (PostgreSQL 16 cần từ Bài 15)
- [x] Tạo repo GitHub `golib` (public), `go mod init github.com/vinhnx-2182/golib`
- [x] Dựng khung thư mục theo mục 2.8 của hồ sơ

Lệnh hay dùng:

```bash
gofmt -l .             # không in file nào
go vet ./...           # sạch
go test ./...          # pass
go test -race ./...    # Nhóm B
go run ./cmd/golib     # CLI (Bài 1–11)
go run ./cmd/golib-api # HTTP API (Bài 12–15)
```

Cách nộp: commit sau mỗi bài (ví dụ `bai6: catalog dùng map theo ISBN`), xong milestone thì dán link repo/commit vào ô nộp. Trước khi nộp chạy đủ 3 lệnh kiểm chứng ở trên và ghi vào README.

## Bài 1 – Tổng quan Go & cài đặt môi trường (2 giờ)

- Thực hành GoLib: Cài Go 1.27, `go mod init`, CLI in `GoLib v0.1`, test đầu tiên
- [x] Kiến thức nền tảng (Tầng A)
- [x] Kiến thức nâng cao (Tầng B, Nhóm B)
- [x] Kiểm tra nhanh
- [x] Bài tập Tầng A (`bai1`)
  - [x] (a) Cài Go 1.27, chạy `go version`, `go env GOROOT GOPATH GOTOOLCHAIN`
  - [x] (b) Cài extension Go cho editor, mở file `.go` để cài gopls
  - [x] (c) Tạo thư mục `golib`, `go mod init github.com/<user>/golib`, đọc `go.mod`
  - [x] (d) Viết `cmd/golib/main.go` in `GoLib v0.1` (dùng biến `version`), chạy `go run ./cmd/golib`
  - [x] (e) `go build -o bin/golib ./cmd/golib` và chạy file đó
- [ ] Bài tập Tầng B (Nhóm B)
- [x] Đối chiếu đúng Yêu cầu kiểm chứng: `go version` in `go version go1.27.x <os>/<arch>`; `go.mod` có đúng hai dòng `module` và `go 1.27.x` (đúng phiên bản vừa in); `go run ./cmd/golib` và `./bin/golib` in đúng một dòng `GoLib v0.1`; hover `fmt.Println` hiện doc comment (gopls hoạt động)
- [x] `gofmt -l .` sạch, `go vet ./...` sạch, `go test ./...` pass
- [x] Học cùng AI và tự đánh giá
- [x] Commit và push

## Bài 2 – Package, module & import (2 giờ)

- Thực hành GoLib: Tách package `internal/catalog`, import, `init`, `go mod tidy`
- [x] Kiến thức nền tảng (Tầng A)
- [x] Kiến thức nâng cao (Tầng B, Nhóm B)
- [x] Kiểm tra nhanh
- [x] Bài tập Tầng A (`bai2`)
  - [x] Bài 1 – Tách package `internal/catalog` và quan sát thứ tự khởi tạo
    - [x] (a) Tạo `internal/catalog/catalog.go` với `MaxLoans`, `titles`, `init`, `Add`, `normalize`, thêm hàm exported `Count() int`
    - [x] (b) Sửa `cmd/golib/main.go` (biến `version` khởi tạo bằng hàm, có `init`)
    - [x] (c) Chạy `go run ./cmd/golib` và ghi lại thứ tự dòng in ra
    - [x] (d) Thử gọi `catalog.normalize("x")` từ `main`, chạy `go build ./...`, rồi xoá dòng đó
    - [x] (e) Tạo thêm `internal/catalog/extra.go` khai báo `package store` để xem lỗi, rồi sửa lại
    - [x] Yêu cầu kiểm chứng: `go run ./cmd/golib` in đúng 5 dòng theo thứ tự `catalog: init`, `main: khởi tạo biến version`, `main: init`, `GoLib v0.2`, `Số đầu sách: 2 · tối đa mượn: 3`; lỗi biên dịch đúng `name normalize not exported by package catalog`; file sai package gây lỗi `found packages catalog (catalog.go) and store (extra.go)`; sau khi sửa, `go vet ./...` không in gì
  - [x] Bài 2 – Thêm dependency `golang.org/x/text` và dùng import alias
    - [x] (a) Chạy `go get golang.org/x/text@latest`, mở `go.mod` và `go.sum`
    - [x] (b) Viết `NormalizeAuthor(name string) string` trong `catalog` dùng `cases.Title(language.Vietnamese).String(name)`
    - [x] (c) Viết `catalog_test.go` kiểm tra `NormalizeAuthor("nguyễn nhật ánh")` trả `"Nguyễn Nhật Ánh"`
    - [x] (d) Trong `main`, import `crand "crypto/rand"` và `"math/rand/v2"`, in `rand.IntN(100)` và độ dài `crand.Text()`
    - [x] (e) Tạm xoá hàm `NormalizeAuthor` và test, chạy `go mod tidy`, quan sát `go.mod`, rồi khôi phục và tidy lại
    - [x] Yêu cầu kiểm chứng: `go test ./...` in `ok github.com/<user>/golib/internal/catalog`; `go.mod` có dòng `require golang.org/x/text v0.x.y` (ngay sau `go get` dòng này có thêm `// indirect` vì chưa file nào import; `go mod tidy` sau khi viết code sẽ bỏ chú thích đó), `go.sum` có dòng `golang.org/x/text v0.x.y h1:` và `golang.org/x/text v0.x.y/go.mod h1:`; `go list -m all` có `golang.org/x/text`; khi không còn import x/text, `go mod tidy` gỡ dòng require; `go vet ./...` sạch
- [x] Bài tập bổ sung (`bai2` – Định dạng, vet và test đầu tiên)
  - [x] (a) Tách `banner(v string) string` sang `cmd/golib/banner.go`, `main` gọi `banner(version)`
  - [x] (b) Viết `cmd/golib/banner_test.go` với `TestBanner` (table-driven, mục 2.4)
  - [x] (c) Cố ý thụt lề bằng dấu cách, chạy `gofmt -l .` rồi `go fmt ./...`
  - [x] (d) Thêm tạm `fmt.Printf("Số sách: %d\n", "ba")` vào `main`, chạy `go build` và `go vet ./...`, sau đó xoá dòng này
  - [x] (e) Sửa `want` thành `"GoLib 0.1"` để thấy test fail, rồi sửa lại
- [x] Bài tập Tầng B (Nhóm B – Bài 3: Workspace hai module và quy tắc internal)
  - [x] (a) Tạo module `github.com/<user>/isbn` cạnh thư mục `golib`, có hàm `Valid(s string) bool` trả true khi `s` đúng 13 chữ số
  - [x] (b) Ở thư mục cha chạy `go work init ./golib ./isbn`
  - [x] (c) Tạo `golib/cmd/checkisbn/main.go` in `isbn.Valid("9786041234567")` và `isbn.Valid("123")`
  - [x] (d) Tạo module thứ ba `golibtools` import `golib/internal/catalog`, thêm vào workspace bằng `go work use` và build
  - [x] (e) Chạy `GOWORK=off go build ./...` trong `golib`
  - [x] Yêu cầu kiểm chứng: `go run ./cmd/checkisbn` in `true false`; build `golibtools` báo `use of internal package github.com/<user>/golib/internal/catalog not allowed`; `GOWORK=off go build ./...` báo `no required module provides package github.com/<user>/isbn`; `go list -m` trong workspace liệt kê đủ 3 module; `go.mod` của golib không có dòng `replace`
- [x] Đối chiếu đúng Yêu cầu kiểm chứng: `gofmt -l .` liệt kê file trước khi `go fmt` và không in gì sau đó; `go vet ./...` báo đúng `fmt.Printf format %d has arg "ba" of wrong type string` khi có dòng lỗi và không in gì sau khi xoá; khi `want` sai, `go test ./...` in `--- FAIL: TestBanner` kèm dòng `banner("0.1") = "GoLib v0.1", want "GoLib 0.1"` và mã thoát khác 0; khi sửa lại, `go test -v ./...` in `--- PASS: TestBanner` và `ok github.com/<user>/golib/cmd/golib`
- [x] `gofmt -l .` sạch, `go vet ./...` sạch, `go test ./...` pass
- [x] Học cùng AI và tự đánh giá
- [x] Commit và push

## Bài 3 – Biến, kiểu dữ liệu & hàm (4 giờ)

- Thực hành GoLib: Hằng/`iota` cho Genre, hàm tính phí trễ hạn, closure sinh ID, con trỏ
- [x] Kiến thức nền tảng (Tầng A)
- [x] Kiến thức nâng cao (Tầng B, Nhóm B)
- [x] Kiểm tra nhanh
- [x] Bài tập Tầng A (`bai3`)
  - [x] Bài 1 – Hằng, `iota` và các kiểu cơ bản
    - [x] (a) Tạo `internal/catalog/rules.go` với kiểu `Genre` (4 thể loại dùng `iota`) và 4 hằng quy tắc; xoá `const MaxLoans = 3` ở `catalog.go` để tránh lỗi `MaxLoans redeclared in this block`
    - [x] (b) Trong `cmd/golib/main.go` in `catalog.Fiction`, `catalog.Tech` và `catalog.MaxLoans`, `catalog.LoanDays`
    - [x] (c) Viết `cmd/typesdemo` in `7/2`, `7%2`, `7.0/2`, `len("Dế Mèn")`, `utf8.RuneCountInString("Dế Mèn")` và giá trị `int8` 127 sau khi `++`
    - [x] (d) Thử lần lượt `var small int8 = 200` và `fee := days * rate` (int nhân float64), ghi lại thông báo lỗi rồi sửa bằng chuyển kiểu
    - [x] Yêu cầu kiểm chứng: `go run ./cmd/golib` in `0 3` và `3 14`; `go run ./cmd/typesdemo` in `3 1 3.5`, `9 6`, `-128`; hai lỗi biên dịch đúng nguyên văn (`overflows`) và (`mismatched types int and float64`); sau khi sửa, `go vet ./...` không in gì và `gofmt -l .` rỗng
  - [x] Bài 2 – Hàm tính phí trễ hạn và table test
    - [x] (a) Viết `LateFee`, `TotalFine` (variadic) và `FeeInfo` (kết quả có tên)
    - [x] (b) Viết `TestLateFee` dạng bảng với ít nhất 7 trường hợp: -1, 0, 1, 3, 20, 21, 30 ngày
    - [x] (c) Viết `TestTotalFine` gồm trường hợp không đối số, hai đối số và truyền slice bằng `fees...`
    - [x] (d) Trong `main` in `TotalFine()`, `TotalFine(5_000, 15_000)`, `FeeInfo(25)`
    - [x] Yêu cầu kiểm chứng: `go test -v ./internal/catalog` in `--- PASS: TestLateFee` và `--- PASS: TestTotalFine`; `LateFee(20)` và `LateFee(30)` cùng bằng 100000; `main` in `0`, `20000`, `100000 true`; cố ý đổi trần thành 90_000 thì `TestLateFee` báo `LateFee(20) = 90000, want 100000`
  - [x] Bài 3 – Closure sinh ID và con trỏ giảm `Available`
    - [x] (a) Viết `NewIDGen(start int) func() int`
    - [x] (b) Viết `Borrow(available *int) bool` và `Return(available *int, copies int)`
    - [x] (c) Trong `main` tạo hai bộ sinh ID bắt đầu từ 1 và 100, gọi xen kẽ, rồi mượn/trả với `avail := 1`
    - [x] (d) Viết `TestBorrow` kiểm tra mượn lần 1 thành công (còn 0), lần 2 thất bại
    - [x] (e) Viết thêm phiên bản `BorrowByValue(available int) bool` và so sánh kết quả
    - [x] Yêu cầu kiểm chứng: `main` in đúng `1 2 3`, `100 4`, `true 0`, `false 0`, `1`; `go test ./...` pass; với `BorrowByValue(avail)` biến `avail` của `main` giữ nguyên giá trị (giải thích được bằng truyền tham trị); `go vet ./...` sạch
- [x] Bài tập Tầng B (Nhóm B – Toolchain, build chéo và nhúng phiên bản)
  - [x] (a) `go mod edit -go=1.26.0`, rồi `go get go@1.27.0` và xem lại `go.mod`
  - [x] (b) Cài `go1.26.8` qua `golang.org/dl`, chạy `go1.26.8 version`, `go1.26.8 test ./...` và `GOTOOLCHAIN=local go1.26.8 test ./...`
  - [x] (c) Build với `-ldflags "-X main.version=0.2.0"`
  - [x] (d) Build chéo Windows amd64 ra `bin/golib.exe`, kiểm tra bằng `go version -m`
- [x] Bài tập Tầng B (Nhóm B – Bài 4, 5: Chính sách phí bằng kiểu hàm; Escape analysis, nil pointer và `new(expr)`)
  - [x] Bài 4 – Chính sách phí bằng kiểu hàm
    - [x] (a) Khai báo `type FeeRule func(daysLate int) int`, viết `PerDay(rate, limit int) FeeRule` và `apply(rule FeeRule, days ...int) int`
    - [x] (b) Tạo quy tắc chuẩn (5.000/100.000), VIP (2.000/40.000) và miễn phí bằng hàm ẩn danh
    - [x] (c) Viết test bảng cho `apply` với ngày trễ 1, 3, 30
    - [x] (d) Chạy đoạn vòng lặp tạo 3 closure với `for i := range 3` và quan sát
    - [x] Yêu cầu kiểm chứng: test pass với kết quả chuẩn 120000, VIP 48000, miễn phí 0; đoạn vòng lặp in `0 1 2`; `LateFee` viết lại được bằng `PerDay(...)` và `TestLateFee` của Bài 2 vẫn pass
  - [x] Bài 5 – Escape analysis, nil pointer và `new(expr)`
    - [x] (a) Viết `cmd/ptrdemo` có hàm `newCounter() *int` trả `&n`
    - [x] (b) Chạy `go build -o /dev/null -gcflags=-m ./cmd/ptrdemo` và tìm dòng về biến `n`
    - [x] (c) Khai báo `var p *int` rồi `fmt.Println(*p)`, chạy và đọc thông báo panic
    - [x] (d) Với Go 1.27, dùng `fee := new(catalog.LateFee(3))`, cộng thêm 5000 qua `*fee` và in kết quả
    - [x] Yêu cầu kiểm chứng: output `-gcflags=-m` có dòng `moved to heap: n`; chương trình nil pointer dừng với `panic: runtime error: invalid memory address or nil pointer dereference`; bản dùng `new(expr)` in `20000` với `go.mod` `go 1.27.x`; khi tạm đặt dòng `go` thấp hơn 1.26 (`go mod edit -go=1.25.0`), `go build` báo `requires go1.26 or later (-lang was set to go1.25; check go.mod)`
- [x] Đối chiếu đúng Yêu cầu kiểm chứng: `go get` in `go: upgraded go 1.26.0 => 1.27.0`, `go.mod` có `go 1.27.0` và không có dòng `toolchain`; `go1.26.8 test ./...` vẫn pass (tự chuyển toolchain), với `GOTOOLCHAIN=local` thì báo `go.mod requires go >= 1.27.0 (running go 1.26.8; GOTOOLCHAIN=local)`; `./bin/golib` in `GoLib v0.2.0`; `go version -m bin/golib.exe` in `bin/golib.exe: go1.27.x` và có `build GOOS=windows`
- [x] `gofmt -l .` sạch, `go vet ./...` sạch, `go test ./...` pass
- [x] Học cùng AI và tự đánh giá
- [x] Commit và push

## Bài 4 – Điều khiển luồng (2 giờ)

- Thực hành GoLib: Vòng lặp menu CLI `list|borrow|return|quit`, `switch`, labeled break
- [x] Kiến thức nền tảng (Tầng A)
- [x] Kiến thức nâng cao (Tầng B, Nhóm B)
- [x] Kiểm tra nhanh
- [x] Bài tập Tầng A (`bai4`)
  - [x] Bài 1 – Menu CLI mượn/trả sách
    - [x] (a) Trong `cmd/golib/main.go`, in dòng `GoLib v0.1` rồi khởi tạo slice 3 sách: `{"9786041000001", "Dế Mèn phiêu lưu ký", Copies 2, Available 2}`, `{"9786041000002", "Số Đỏ", 1, 0}`, `{"9786041000003", "Tắt đèn", 3, 3}`
    - [x] (b) Đọc từng dòng bằng `bufio.Scanner`, tách bằng `strings.Fields`, bỏ qua dòng trống
    - [x] (c) Dùng `switch` xử lý `list` (in `<stt>. <tên> [<isbn>] còn <Available>/<Copies>`), `borrow <isbn>` (giảm Available, báo `hết sách: <tên>` khi Available bằng 0), `return <isbn>` (tăng Available, không vượt Copies), ISBN lạ báo `không tìm thấy: <isbn>`, lệnh lạ báo `lệnh không hợp lệ: "<lệnh>"`
    - [x] (d) Thoát bằng `break` có nhãn khi gặp `quit`, kiểm tra `sc.Err()` và in `tạm biệt`
    - [x] Yêu cầu kiểm chứng: lệnh `printf 'borrow 9786041000002\nborrow 9786041000001\nreturn 9786041000001\nborrow 123\nhelp\nquit\nlist\n' | go run ./cmd/golib` in đúng 7 dòng: `GoLib v0.1`, `hết sách: Số Đỏ`, `đã mượn: Dế Mèn phiêu lưu ký`, `đã trả: Dế Mèn phiêu lưu ký`, `không tìm thấy: 123`, `lệnh không hợp lệ: "help"`, `tạm biệt` — lệnh `list` sau `quit` không được xử lý; `echo $?` in `0`; `go vet ./...` không báo gì
  - [x] Bài 2 – Hàm phí trễ hạn và bảng phí
    - [x] (a) Chuyển `LateFee(daysLate int) int` sang `internal/catalog/fee.go` (package chỉ có một `LateFee`) và viết lại thân bằng `switch` không biểu thức: trả 0 khi `daysLate <= 0`, 5.000 đ/ngày, tối đa 100.000 đ (dùng hằng của Bài 3 — trong repo tên là `LateFeePerDay`, `MaxLateFee`, tương ứng `FinePerDay`, `MaxFine` trong đề)
    - [x] (b) Viết `TotalLateFee(days ...int) int` nhận số ngày trễ của nhiều phiếu và cộng phí, dùng `continue` bỏ qua phiếu đúng hạn
    - [x] (c) Viết table-driven test với 6 trường hợp: -3, 0, 1, 19, 20, 45 ngày
    - [x] (d) Thêm lệnh `fees` vào menu in bảng phí cho 0, 5, 10, 15, 20, 25 ngày bằng `for d := range 26` kết hợp `continue` khi `d%5 != 0`
    - [x] Yêu cầu kiểm chứng: `go test -v ./internal/catalog` báo PASS cho đủ 6 subtest với kết quả mong đợi 0, 0, 5000, 95000, 100000, 100000; `TotalLateFee(0, 2, -1, 30)` trả `110000`; lệnh `fees` in đúng 6 dòng, dòng cuối là `25 ngày: 100000 đ`
- [x] Bài tập Tầng B (Nhóm B – Bài 3: Iterator sách còn trên kệ)
  - [x] (a) Trong `internal/catalog` viết `OnShelf(books []Book) iter.Seq[Book]` chỉ trả sách có `Available > 0`, và `Indexed(books []Book) iter.Seq2[int, string]` trả (số thứ tự từ 1, tên sách)
  - [x] (b) Đổi lệnh `list` của menu sang dùng `Indexed`; thêm lệnh `shelf` in các sách còn trên kệ bằng `OnShelf`
  - [x] (c) Viết test: `slices.Collect(OnShelf(books))` với 3 sách mẫu trả đúng 2 tên; một test khác `break` ngay ở phần tử đầu và đếm số lần thân vòng lặp chạy
  - [x] (d) Cố ý xoá dòng `if !yield(b) { return }` thay bằng `yield(b)`, chạy lại test để quan sát panic rồi khôi phục
  - [x] Yêu cầu kiểm chứng: `go test -run OnShelf -v ./internal/catalog` PASS: Collect trả `[Dế Mèn phiêu lưu ký Tắt đèn]`, thân vòng lặp chạy đúng 1 lần khi `break`; ở bước cố ý làm sai, test thất bại với thông báo chứa "range function continued iteration after function for loop body returned false"; sau khi khôi phục, `go vet ./...` sạch
- [x] Đối chiếu đúng Yêu cầu kiểm chứng (output lệnh, `go test`, `curl`)
- [x] `gofmt -l .` sạch, `go vet ./...` sạch, `go test ./...` pass
- [x] Học cùng AI và tự đánh giá
- [x] Commit và push

## Bài 5 – Generics (2 giờ)

- Thực hành GoLib: `Filter`, `Map`, `Max[T cmp.Ordered]`, `Repo[K, V]`, generic method
- [x] Kiến thức nền tảng (Tầng A)
- [x] Kiến thức nâng cao (Tầng B, Nhóm B)
- [x] Kiểm tra nhanh
- [x] Bài tập Tầng A (`bai5`)
  - [x] Bài 1 – Bộ hàm Filter, Map, MaxOf cho catalog
    - [x] (a) Tạo `internal/catalog/generic.go` với `Filter[T any]`, `Map[T, U any]` và `MaxOf[T cmp.Ordered](s []T) (T, bool)` trả `(zero, false)` khi slice rỗng
    - [x] (b) Dùng trong menu: lệnh `titles` in tên các cuốn còn trên kệ, lệnh `newest` in năm xuất bản lớn nhất
    - [x] (c) Viết test: Filter trên 3 sách mẫu (Available 2, 0, 1) trả 2 sách; MaxOf `[]int{2019, 2023, 2021}` trả `2023, true`; MaxOf `[]string{"SQL", "Go", "AI"}` trả `"SQL", true`; MaxOf slice rỗng trả `0, false`
    - [x] (d) Thử đổi ràng buộc của MaxOf sang `comparable`, ghi lại lỗi biên dịch rồi đổi lại
    - [x] Yêu cầu kiểm chứng: `go test -run "Filter|Map|MaxOf" -v ./internal/catalog` PASS; ở bước thử, `go build ./...` báo lỗi chứa "invalid operation" và tên toán tử `>`; sau khi đổi lại, `go vet ./...` sạch
  - [x] Bài 2 – Kho lưu trữ generic Repo[K, V]
    - [x] (a) Tạo `internal/store/repo.go` với `Repo[K comparable, V any]`, `NewRepo`, `Put`, `Get` (trả `(V, bool)`), `Delete`, `Len`
    - [x] (b) Dùng `Repo[string, catalog.Book]` (khoá ISBN) và `Repo[int, catalog.Member]` (khoá ID) trong `cmd/golib/main.go`
    - [x] (c) Viết test: Put 2 sách rồi `Get` đúng ISBN trả sách và `true`; `Get("000")` trả `Book{}` và `false`; Delete xong `Len()` giảm 1; Repo Member độc lập với Repo Book
    - [x] Yêu cầu kiểm chứng: `go test -v ./internal/store` PASS với ít nhất 4 trường hợp; trong test, `got == catalog.Book{}` là `true` cho khoá không tồn tại; `go vet ./...` sạch
- [x] Bài tập Tầng B (Nhóm B – Bài 3: Generic method Go 1.27 và ràng buộc `~`)
  - [x] (a) Xác nhận dòng `go` trong go.mod bằng `grep "^go " go.mod` (module tạo bằng go1.27.1 có `go 1.27.1`); nếu thấp hơn 1.27 thì chạy `go get go@1.27.0`
  - [x] (b) Viết `type List[E any] []E` với generic method `Map[F any](f func(E) F) List[F]` và method thường `Filter(keep func(E) bool) List[E]`
  - [x] (c) Viết `type VND int` và `Sum[T Number]` với `Number` là `~int | ~int64 | ~float64`; tính tổng phí của các phiếu trễ hạn có kiểu `[]VND`
  - [x] (d) Viết test cho `List[Book].Map` cả hai cách gọi (suy luận và `Map[string]`), test `Sum[]VND{5000, 15000, 100000}...` trả `VND(120000)`
  - [x] (e) Thử khai báo interface có method `Map[F any](...)` và thử bỏ `~` trong `Number`, ghi lại lỗi biên dịch
  - [x] (f) Tạm hạ dòng go bằng `go mod edit -go=1.26.0`, chạy `go build ./...` và ghi lại lỗi, rồi nâng lại bằng `go get go@1.27.0`
  - [x] Yêu cầu kiểm chứng: với `go 1.26.0`, `go build ./...` báo `generic method requires go1.27 or later (-lang was set to go1.26; check go.mod)`; `go get go@1.27.0` in `go: upgraded go 1.26.0 => 1.27.0` và sau đó `grep "^go " go.mod` in `go 1.27.0`; `go test -v ./internal/catalog` PASS, trong đó Map trả `[Go SQL]` cho 2 sách mẫu; hai bước thử đều thất bại lúc biên dịch (lỗi thứ nhất nêu `interface method must have no type parameters`, lỗi thứ hai nêu `VND does not satisfy Number`); khôi phục xong `go vet ./...` sạch
- [x] Đối chiếu đúng Yêu cầu kiểm chứng (output lệnh, `go test`, `curl`)
- [x] `gofmt -l .` sạch, `go vet ./...` sạch, `go test ./...` pass
- [x] Học cùng AI và tự đánh giá
- [x] Commit và push

## Bài 6 – Cấu trúc dữ liệu: array, slice, map, struct (4 giờ)

- Thực hành GoLib: Catalog bằng slice/map/struct: thêm, xoá, tìm, sắp xếp, nhóm theo Genre
- [x] Kiến thức nền tảng (Tầng A)
- [x] Kiến thức nâng cao (Tầng B, Nhóm B)
- [x] Kiểm tra nhanh
- [x] Bài tập Tầng A (`bai6`)
  - [x] Bài 1 – Catalog với slice và chỉ mục ISBN
    - [x] (a) Trong `internal/catalog` khai báo struct `Book` đúng các trường chuẩn của GoLib và kiểu `Catalog` gồm `books []Book` và `byISBN map[string]int`
    - [x] (b) Viết `NewCatalog`, `Add` (trả `ErrDuplicate` khi trùng ISBN), `Find(isbn) (Book, bool)`, `Remove(isbn) bool` dùng `slices.IndexFunc` + `slices.Delete` và dựng lại chỉ mục
    - [x] (c) Viết table-driven test: nạp 5 sách mẫu, thêm trùng ISBN, xoá sách thứ 2, xoá ISBN không tồn tại, rồi `Find` sách thứ 5
    - [x] Yêu cầu kiểm chứng: `go test -run Catalog -v ./internal/catalog` PASS; `errors.Is(err, ErrDuplicate)` đúng khi thêm trùng; `Remove("9786041000002")` trả `true`, `Remove("000")` trả `false`; sau khi xoá `Find("9786041000005")` vẫn trả đúng sách "Go" và `Len()` bằng 4
  - [x] Bài 2 – Báo cáo theo thể loại
    - [x] (a) Viết `CountByGenre() map[Genre]int` và `GroupByGenre() map[Genre][]Book`
    - [x] (b) Viết `genreName(g Genre) string` bằng `switch` (Fiction, Science, History, Tech)
    - [x] (c) Thêm lệnh `report` vào CLI in mỗi dòng `<Thể loại>: <số đầu sách>` theo thứ tự Genre tăng dần bằng `slices.Sorted(maps.Keys(...))`
    - [x] (d) Chạy lệnh hai lần liên tiếp và so sánh output
    - [x] Yêu cầu kiểm chứng: với 5 sách mẫu, `echo report | go run ./cmd/golib` in đúng 4 dòng theo thứ tự `Fiction: 2`, `Science: 1`, `History: 1`, `Tech: 1` (có thể kèm dòng tiêu đề/kết thúc của menu); chạy hai lần rồi `diff` hai output không có khác biệt; `GroupByGenre()[Fiction]` có đúng 2 phần tử
  - [x] Bài 3 – Sắp xếp, tìm kiếm và so sánh struct
    - [x] (a) Viết `SortedByYear() []Book` trả **bản sao** sắp xếp năm giảm dần, cùng năm thì theo tên tăng dần (`slices.SortFunc`, `cmp.Compare`, `cmp.Or`)
    - [x] (b) Viết `ByAuthor(name string) []Book` trả slice rỗng (không nil) khi không có kết quả
    - [x] (c) Dùng struct ẩn danh làm bảng test và so sánh `Book` bằng `==` trong test
    - [x] (d) Kiểm tra thứ tự gốc của catalog không đổi sau khi gọi `SortedByYear`
    - [x] Yêu cầu kiểm chứng: `go test -v ./internal/catalog` PASS; với 5 sách mẫu, tên sách theo `SortedByYear()` là `[Go Vũ trụ Dế Mèn phiêu lưu ký Số Đỏ Việt sử ký]`, còn thứ tự gốc vẫn bắt đầu bằng "Dế Mèn phiêu lưu ký"; `ByAuthor("không có")` có `len` 0 và khác `nil`; `go vet ./...` sạch
- [x] Bài tập Tầng B (Nhóm B – Bài 4, 5: aliasing và cấp phát trước)
  - [x] Bài 4 – Tái hiện và sửa lỗi aliasing
    - [x] (a) Viết hàm `OnShelf(books []Book) []Book` theo kiểu lọc tại chỗ `out := books[:0]` như mục 3.1 (trong repo `OnShelf` đã là iterator của Bài 4 nên đặt tên `OnShelfList`)
    - [x] (b) Viết test chứng minh lỗi: sau khi gọi, dữ liệu của slice đầu vào bị ghi đè
    - [x] (c) Sửa hàm để không còn sửa đầu vào (cấp phát slice kết quả mới với `make(..., 0, len(books))` hoặc làm trên `slices.Clone`)
    - [x] (d) Viết thêm test cho tình huống `append` trên slice con: dùng full slice expression `s[:n:n]` để bảo đảm `append` không ghi vào mảng nền gốc
    - [x] Yêu cầu kiểm chứng: trước khi sửa, test chứng minh lỗi thất bại đúng như dự đoán (phần tử thứ hai của đầu vào bị thay bằng sách khác); sau khi sửa, `go test -run OnShelf -v ./internal/catalog` PASS và đầu vào giữ nguyên (so sánh bằng `slices.Equal` với bản sao lưu trước khi gọi); `go vet ./...` sạch
  - [x] Bài 5 – Cấp phát trước và benchmark
    - [x] (a) Viết `TitlesGrow` (không cấp phát trước) và `TitlesPrealloc` (`make([]string, 0, len(books))`); `IndexByISBN` với gợi ý dung lượng map
    - [x] (b) Tạo dữ liệu 1.000 sách trong file test và viết hai benchmark dùng `b.Loop()`
    - [x] (c) Chạy `go test -bench . -benchmem ./internal/catalog` và ghi lại ns/op, B/op, allocs/op
    - [x] (d) Giải thích ngắn trong comment vì sao số lần cấp phát khác nhau
    - [x] Yêu cầu kiểm chứng: kết quả benchmark cho thấy `TitlesPrealloc` có đúng `1 allocs/op` còn `TitlesGrow` có số allocs/op lớn hơn hẳn (khoảng 10 trở lên với 1.000 phần tử) và B/op lớn hơn; test thường vẫn PASS khi chạy `go test ./...`
- [x] Đối chiếu đúng Yêu cầu kiểm chứng (output lệnh, `go test`, `curl`)
- [x] `gofmt -l .` sạch, `go vet ./...` sạch, `go test ./...` pass
- [x] Học cùng AI và tự đánh giá
- [x] Commit và push

## Bài 7 – Method & interface (4 giờ)

- Thực hành GoLib: Method cho Book/Loan, `Store` interface, `MemoryStore`, `Stringer`
- [x] Kiến thức nền tảng (Tầng A)
- [x] Kiến thức nâng cao (Tầng B, Nhóm B)
- [x] Kiểm tra nhanh
- [x] Bài tập Tầng A (`bai7`)
  - [x] Bài 1 – Method cho Genre, Book và Loan
    - [x] (a) Trong `internal/catalog` viết `Genre.String()` (trả `Genre(n)` với giá trị ngoài khoảng) và `Genre.Valid()`
    - [x] (b) Viết `Book.IsAvailable()`, `Book.Label()`, `Book.String()` bằng value receiver; `(*Book).Borrow() bool` và `(*Book).Return()` bằng pointer receiver
    - [x] (c) Viết `(Loan).IsReturned() bool` dựa trên `ReturnedAt != nil` và `(*Loan).MarkReturned(t time.Time)`
    - [x] (d) Trong `cmd/golib/main.go` tạo sách `ID: 1, Genre: catalog.Tech, Copies: 2, Available: 2`, gọi `Borrow()` ba lần và in từng kết quả (chạy bằng lệnh `demo` của menu, vì `main` đọc lệnh từ stdin)
    - [x] Yêu cầu kiểm chứng: `echo demo | go run ./cmd/golib` in lần lượt `true true false` (mỗi giá trị một dòng), rồi `#1 Lập trình Go (2024) [Tech] 0/2` và `Genre(9)`; `go vet ./...` không có cảnh báo
  - [x] Bài 2 – Store interface và MemoryStore
    - [x] (a) Tạo `internal/store/store.go` với `Store` interface (`Add`, `Get`, `Update`, `List`) và `MemoryStore` + `NewMemoryStore()`
    - [x] (b) Viết `CountAvailable(s Store) int` (đếm số đầu sách còn bản trên kệ)
    - [x] (c) Viết test table-driven: `Add` cấp ID 1, 2, 3; `Get` ID không tồn tại trả `ok == false`; `Update` ID lạ trả `false`; `List` sắp xếp theo ID
    - [x] (d) Thử tạm dòng `var _ Store = MemoryStore{}`, chạy `go build ./...`, ghi lại thông báo rồi xoá dòng đó (giữ lại dạng đúng `var _ Store = (*MemoryStore)(nil)`)
    - [x] Yêu cầu kiểm chứng: `go test ./internal/store -v` PASS với ít nhất 4 test con; thông báo lỗi ở bước (d): `cannot use MemoryStore{} (value of struct type MemoryStore) as Store value in variable declaration: MemoryStore does not implement Store (method Add has pointer receiver)`
  - [x] Bài 3 – Type switch và embedding
    - [x] (a) Viết `Describe(v any) string` với các nhánh `nil`, `int`, `string`, `fmt.Stringer`, `default`
    - [x] (b) Khai báo `EBook` nhúng `Book` và thêm `FileSizeMB int`; `EBook.String()` in thêm dung lượng
    - [x] (c) In `Describe` cho `42`, `"Go"`, `catalog.Tech`, `3.14`, `nil`, một `EBook` (lệnh `describe` của menu); gọi `eb.Borrow()` rồi in `eb.Available`
    - [x] Yêu cầu kiểm chứng: `echo describe | go run ./cmd/golib` in đủ 6 dòng `int 42`, `string "Go"`, `Stringer Tech`, `kiểu khác float64`, `nil`, `Stringer ... [ebook 12MB]`; sau `Borrow()` `Available` giảm đúng 1; chương trình không panic
- [x] Bài tập Tầng B (Nhóm B)
  - [x] Bài 4 – Interface nhỏ, kiểm tra lúc biên dịch và fake
    - [x] (a) Tách `Store` thành `BookReader` (`Get`, `List`) và `BookWriter` (`Add`, `Update`) rồi ghép lại bằng embedding interface
    - [x] (b) Viết `Report(r BookReader) string` và `fakeReader` trong file `_test.go` (`internal/store/report_test.go`)
    - [x] (c) Thêm `var _ Store = (*MemoryStore)(nil)` (trong `memory.go`) và `var _ fmt.Stringer = Genre(0)` (trong `genre.go`)
    - [x] (d) Đổi tạm method `List` thành `All` trong `MemoryStore`, chạy `go build ./...`, ghi lại lỗi rồi hoàn tác
    - [x] Yêu cầu kiểm chứng: `go test ./internal/store -run TestReport -v` PASS mà không dùng `MemoryStore`; lỗi ở bước (d): `internal\store\memory.go:17:15: cannot use (*MemoryStore)(nil) (value of type *MemoryStore) as Store value in variable declaration: *MemoryStore does not implement Store (missing method List)`
  - [x] Bài 5 – Generic method với Go 1.27
    - [x] (a) `grep "^go " go.mod` in `go 1.27.4` (đã từ 1.27)
    - [x] (b) Khai báo `type Shelf []catalog.Book` (`cmd/golib/shelf.go`) với generic method `Map[T any]` và method thường `Filter(keep func(catalog.Book) bool) Shelf`
    - [x] (c) Dùng `Map` lấy danh sách tiêu đề (`[]string`) và năm (`[]int`) của sách `Tech` còn trên kệ (lệnh `tech` của menu)
    - [x] (d) Thử khai báo interface `TitleMapper` và dòng `var _ TitleMapper = Shelf{}`, ghi lại lỗi rồi xoá
    - [x] (e) Tạm hạ dòng go bằng `go mod edit -go=1.26.0`, chạy `go build`, ghi lại lỗi rồi nâng lại bằng `go get go@1.27.0`
    - [x] Yêu cầu kiểm chứng: `printf 'tech\nquit\n' | go run ./cmd/golib` in `[Go Rust] [2015 2018]`; lỗi (d): `cannot use Shelf{} (value of slice type Shelf) as TitleMapper value in variable declaration: Shelf does not implement TitleMapper (wrong type for method Map)`; với `go 1.26.0`, `go build` báo `generic method requires go1.27 or later (-lang was set to go1.26; check go.mod)` (ở `internal/catalog/list.go:20`, vì `List.Map` của bài 5 cũng là generic method); `go get go@1.27.0` in `go: upgraded go 1.26.0 => 1.27.0` và build lại được
- [x] Đối chiếu đúng Yêu cầu kiểm chứng (output lệnh, `go test`, `curl`)
- [x] `gofmt -l .` sạch, `go vet ./...` sạch, `go test ./...` pass
- [x] Học cùng AI và tự đánh giá
- [x] Commit và push

## Bài 8 – Xử lý lỗi (4 giờ)

- Thực hành GoLib: `ErrNotFound`, `ErrNoCopies`, `ErrLimitReached`, `%w`, `errors.Is/As`
- [x] Kiến thức nền tảng (Tầng A)
- [x] Kiến thức nâng cao (Tầng B, Nhóm B)
- [x] Kiểm tra nhanh
- [x] Bài tập Tầng A (`bai8`)
  - [x] Bài 1 – Lỗi nghiệp vụ sentinel và test bảng
    - [x] (a) Khai báo `ErrNotFound`, `ErrNoCopies`, `ErrLimitReached` trong `internal/catalog/errors.go`, dùng lại hằng `MaxLoans` (= 3) của Bài 3
    - [x] (b) Viết `Library` với `Borrow(bookID, memberID int) error` (`internal/catalog/library.go`), bọc lỗi bằng `%w` kèm ngữ cảnh
    - [x] (c) Viết `TestBorrowErrors` dạng bảng với 4 trường hợp (không có sách, hết bản, quá giới hạn, hợp lệ) so sánh bằng `errors.Is`
    - [x] (d) Trong CLI, ánh xạ từng loại lỗi sang câu tiếng Việt bằng `switch` + `errors.Is` (`cmd/golib/errmsg.go`, lệnh `lend <bookID> <memberID>`)
    - [x] Yêu cầu kiểm chứng: `go test ./internal/catalog -run TestBorrowErrors -v` PASS đủ 4 test con; `printf 'lend 99 1\nquit\n' | go run ./cmd/golib` in `Không tìm thấy sách`; đổi tạm `%w` thành `%v` (nhánh không có sách) thì test con "không có sách" FAIL với `Borrow = borrow book 99 for member 1: not found, muốn errors.Is(err, not found)` (đã hoàn tác)
  - [x] Bài 2 – Kiểm tra dữ liệu sách bằng errors.Join
    - [x] (a) Viết `ValidationError` (pointer receiver) và `Book.Validate() error` kiểm tra ISBN 13 ký tự, Title không rỗng, `Copies >= 1`, `0 <= Available <= Copies` (`internal/catalog/validate.go`)
    - [x] (b) Lệnh `validate` của menu gọi `Validate()` cho một sách sai 3 trường và một sách hợp lệ
    - [x] (c) Lấy lỗi con đầu tiên bằng `errors.AsType[*ValidationError]` (bọc trong `FirstValidationError`) và in tên trường
    - [x] Yêu cầu kiểm chứng: `printf 'validate\nquit\n' | go run ./cmd/golib` in đúng 3 dòng `ISBN: must have 13 digits`, `Title: is empty`, `Available: must be in [0, Copies]`, rồi `lỗi đầu tiên ở trường ISBN` và `Validate() == nil: true`; `gofmt -l .` sạch và `go vet` sạch trên `./cmd/golib ./internal/...`
  - [x] Bài 3 – defer, panic và recover khi nhập dữ liệu
    - [x] (a) Viết `parseLine` tách dòng `ISBN;Title` (cố ý không kiểm tra độ dài) và `safeParse` dùng `defer` + `recover` + named result (`cmd/golib/ingest.go`)
    - [x] (b) Lệnh `import` nhập 3 dòng `"9786041234567;Go"`, `"bad-line"`, `"9786049876543;Rust"`, đếm số dòng thành công/lỗi và in từng lỗi
    - [x] (c) Xoá tạm khối `defer ... recover` và chạy lại để quan sát (đã hoàn tác)
    - [x] Yêu cầu kiểm chứng: có `recover`, `import` in `nhập 2/3 dòng, 1 lỗi` và lỗi chứa `index out of range [1] with length 1`, thoát bình thường (exit code 0); không có `recover`, in `panic: runtime error: index out of range [1] with length 1` và `exit status 2`
- [x] Bài tập Tầng B (Nhóm B)
  - [x] Bài 4 – Kiểu lỗi có ngữ cảnh LoanError
    - [x] (a) Viết `LoanError` có `Op`, `MemberID`, `BookID`, `Err` và method `Unwrap()` (`internal/catalog/errors.go`)
    - [x] (b) `Library.Borrow` và `Library.Return` trả `*LoanError` bọc sentinel tương ứng (`Return` là hàm mới)
    - [x] (c) Ở CLI bọc thêm một lớp `fmt.Errorf("cli: %w", err)` rồi dùng `errors.AsType[*LoanError]` in "thao tác ... sách ... thất bại" (`lendFailure` trong `cmd/golib/errmsg.go`)
    - [x] (d) Viết `TestLoanErrorIsAndAs`: kiểm tra đồng thời `errors.Is(err, ErrNoCopies)` và `errors.AsType` lấy đúng `BookID`
    - [x] Yêu cầu kiểm chứng: `go test ./internal/catalog -v` PASS, có `TestLoanErrorIsAndAs` xác nhận cả hai cách phân loại trên cùng một lỗi bọc 2 lớp; `printf 'lend 2 1\nquit\n' | go run ./cmd/golib` in `thao tác borrow sách book=2 (bạn đọc 1) thất bại: Sách đã hết bản`, thành công in `Đã mượn sách book=1 cho bạn đọc 1`
  - [x] Bài 5 – Săn bẫy: nil có kiểu và bọc *E
    - [x] (a) Viết `validateBad` (trả `*ValidationError` nil qua `error`) và in `validateBad(sách hợp lệ) == nil` (lệnh `trap`)
    - [x] (b) Sửa thành `validateOK` trả `nil` tường minh, viết `TestValidateOK` bảo vệ
    - [x] (c) Viết `CodeError` có `Error()` value receiver, bọc `&CodeError{422}` bằng `%w` và thử `errors.As` với `var ce CodeError`
    - [x] (d) Chạy `go vet ./...` với Go 1.27 và đọc cảnh báo
    - [x] Yêu cầu kiểm chứng: `validateBad` in `false`, `validateOK` in `true` và test PASS; `errors.As` với `&CodeError{...}` in `false`, với `CodeError{...}` in `true 422`; với Go 1.27, `go vet ./cmd/golib` báo đúng dòng `fmt.Errorf("handler: %w", &CodeError{422})`: `%w wants operand of error type CodeError, not pointer type *CodeError (defeats errors.Is)`, exit code 1 (đã sửa bằng cách gán `var ptrErr error = &CodeError{422}` rồi bọc `ptrErr`, vet sạch)
- [x] Đối chiếu đúng Yêu cầu kiểm chứng (output lệnh, `go test`, `curl`)
- [x] `gofmt -l .` sạch, `go vet ./...` sạch, `go test ./...` pass
- [x] Học cùng AI và tự đánh giá
- [x] Commit và push

## Bài 9 – Concurrency (đồng thời) (4 giờ)

- Thực hành GoLib: Nhập sách đồng thời: goroutine, channel, worker pool, `context`, `-race`
- [x] Kiến thức nền tảng (Tầng A)
- [x] Kiến thức nâng cao (Tầng B, Nhóm B)
- [x] Kiểm tra nhanh
- [x] Bài tập Tầng A (`bai9`)
  - [x] Bài 1 – Goroutine và WaitGroup thay cho time.Sleep
    - [x] (a) Lệnh `import kho-a.csv kho-b.csv kho-c.csv` của `cmd/golib` giả lập đọc bằng cách in tên và `time.Sleep(100 * time.Millisecond)` (`cmd/golib/concurrent.go`; `import` không tham số vẫn là demo Bài 8)
    - [x] (b) `importGo`: mỗi nguồn một goroutine bằng `wg.Go`, in `xong` sau `wg.Wait()`
    - [x] (c) `importAdd`: viết lại bằng `wg.Add(1)` + `defer wg.Done()` (lệnh `import` dùng bản này); ghi qua `syncWriter` để nhiều goroutine cùng in một `io.Writer` không bị race
    - [x] (d) Lệnh `importtime` đo bản tuần tự và bản đồng thời bằng `time.Since`
    - [x] Yêu cầu kiểm chứng: `import ...` in đủ 3 dòng `đang nhập ...` (thứ tự đổi giữa các lần chạy) rồi `xong` ở dòng cuối; `importtime` in `tuần tự: 300ms`, `đồng thời: 100ms`; `go vet ./cmd/golib ./internal/...` sạch; `go run -race ./cmd/golib import kho-a.csv kho-b.csv kho-c.csv` không có `WARNING: DATA RACE` (cần cgo: đã cài gcc, `CGO_ENABLED=1`)
  - [x] Bài 2 – Channel, select và context timeout
    - [x] (a) `gen(lines ...string) <-chan string` đóng channel khi gửi xong, lệnh `gen` in mọi dòng bằng `for range`
    - [x] (b) `fetchSource(ctx, name, d)` chọn giữa `time.Timer` và `ctx.Done()`, lỗi bọc `ctx.Err()` bằng `%w`
    - [x] (c) Lệnh `fetch` gọi `fetchSource` với timeout 100ms cho hai nguồn 50ms và 300ms
    - [x] (d) `select` có `default` đọc channel `notify` rỗng
    - [x] Yêu cầu kiểm chứng: `printf 'fetch\nquit\n' | go run ./cmd/golib` in `dữ liệu từ kho-a`, `fetch kho-b: context deadline exceeded`, `errors.Is(err, context.DeadlineExceeded): true`, `chưa có thông báo`, rồi `tạm biệt` (thoát bình thường, không deadlock)
  - [x] Bài 3 – SafeStore, worker pool và race detector
    - [x] (a) Tạo `internal/importer` với `SafeStore` (`sync.RWMutex`), `parseLine` trả `error` cho dòng sai và `ImportAll(lines, workers, st)`
    - [x] (b) `TestImportAll` với 1000 dòng (900 ISBN khác nhau) + 2 dòng hỏng, chạy với 1, 4 và 16 worker
    - [x] (c) `TestCounterRace`: bản `n++` mất lần cộng (`n = 61320, muốn 100000`); với `-race` in `WARNING: DATA RACE` (`Write at ... by goroutine 9` / `Previous write at ... by goroutine 11`) và `testing.go:1867: race detected during execution of test` (exit code 1)
    - [x] (d) Sửa bộ đếm bằng `atomic.Int64` (`ImportAll` cũng đếm bằng `atomic.Int64`) và chạy lại: PASS
    - [x] Yêu cầu kiểm chứng: `go test -count=10 -run TestImportAll -v ./internal/importer` PASS cả 10 lần, mỗi lần `added=900 bad=2`; `go test -race -count=10 -run TestImportAll -v ./internal/importer` PASS cả 10 lần với `added=900 bad=2` và không có `WARNING: DATA RACE`; bản `n++` FAIL với `race detected during execution of test`, bản `atomic.Int64` PASS với `-race`
- [x] Bài tập Tầng B (Nhóm B)
  - [x] Bài 4 – Pipeline và errgroup tự viết
    - [x] (a) Viết `gen(ctx, ...)`, `parseStage`, `merge` (`internal/importer/pipeline.go`) và `Pipeline` chạy fan-out 3 giai đoạn parse (lệnh `pipeline` của menu)
    - [x] (b) Viết `Group` với `WithContext`/`Go`/`Wait` (`internal/importer/group.go`): lỗi đầu tiên được ghi lại rồi mới huỷ ctx
    - [x] (c) `ImportSources` nhập 3 nguồn giả lập (10ms, 20ms trả lỗi, 1 giờ) bằng `Group`, mỗi nguồn đẩy sách vào `SafeStore` (lệnh `sources`)
    - [x] (d) So sánh API với `golang.org/x/sync/errgroup` (đọc `go doc` v0.25.0), ba điểm khác: (1) errgroup có `SetLimit(n)`, `Go` chặn khi đủ n goroutine, `Group.Go` không bao giờ chặn; (2) errgroup có `TryGo(f) bool`; (3) errgroup dùng `context.WithCancelCause` nên `context.Cause(ctx)` trả lỗi gốc, `Group` dùng `WithCancel` nên chỉ có `context.Canceled`
    - [x] Yêu cầu kiểm chứng: `printf 'pipeline\nquit\n' | go run ./cmd/golib` in đủ 3 tiêu đề `C`, `Go`, `Rust` (đã sắp xếp vì thứ tự ra của fan-out không xác định; dòng hỏng bị bỏ); `sources` in `lỗi: kho-b: checksum mismatch` và `TestImportSources` xác nhận `Wait()` trả lỗi đó sau dưới 100ms (kho-c 1 giờ bị huỷ); `go test -race ./internal/importer` PASS
  - [x] Bài 5 – Test đồng thời với testing/synctest
    - [x] (a) `TestFetchTimeout` trong `synctest.Test`: timeout 5 giây, kiểm tra `time.Since(start) == 5*time.Second` (đồng hồ giả, chạy `0.00s` thời gian thật)
    - [x] (b) `TestPipelineCancelNoLeak`: lấy 1 phần tử rồi `cancel()`, bubble không được còn goroutine nào
    - [x] (c) Xoá tạm nhánh `case <-ctx.Done()` trong `parseStage` (chỉ để `out <- b`), chạy lại rồi hoàn tác
    - [x] (d) Go 1.27: `TestImportSourcesFailFast` dùng `synctest.Sleep(25 * time.Millisecond)` thay cho cặp `time.Sleep` + `synctest.Wait()`
    - [x] Yêu cầu kiểm chứng: `go test -race -run "FetchTimeout|NoLeak" -v ./internal/importer` PASS (`0.00s` mỗi test dù timeout là 5 giây); khi bỏ nhánh `ctx.Done()`, `TestPipelineCancelNoLeak` FAIL với `panic: deadlock: main bubble goroutine has exited but blocked goroutines remain` và stack trace có `goroutine 12 [chan send (durable), synctest bubble 1]` trong `parseStage`; hoàn tác thì PASS lại (cả khi chạy với `-race`)
- [x] Đối chiếu đúng Yêu cầu kiểm chứng (output lệnh, `go test`, `curl`)
- [x] `gofmt -l .` sạch, `go vet ./...` sạch, `go test ./...` pass
- [x] Học cùng AI và tự đánh giá
- [x] Commit và push

## Bài 10 – Làm việc với I/O và file (4 giờ)

- Thực hành GoLib: Đọc/ghi `data/books.csv`, `bufio`, `WalkDir`, `os.Root`, `embed`
- [x] Kiến thức nền tảng (Tầng A)
- [x] Kiến thức nâng cao (Tầng B, Nhóm B)
- [x] Kiểm tra nhanh
- [x] Bài tập Tầng A (`bai10`)
  - [x] Bài 1 – Đọc/ghi catalog CSV qua io.Reader/io.Writer
    - [x] (a) Trong `internal/store/csv.go` viết `ReadBooks(r io.Reader)` và `WriteBooks(w io.Writer, books)` (`FieldsPerRecord = 8`, lỗi nghiệp vụ kèm số dòng bằng `FieldPos`)
    - [x] (b) Test bảng `TestCSV` với `strings.NewReader`, `bytes.Buffer`, có ca tên sách chứa dấu phẩy
    - [x] (c) Ca lỗi: dòng thiếu cột, năm không phải số, thể loại lạ
    - [x] (d) Kiểm tra round-trip: đọc rồi ghi lại ra đúng chuỗi ban đầu
    - [x] Yêu cầu kiểm chứng: `go test ./internal/store -run TestCSV -v` PASS; ca thiếu cột chứa `wrong number of fields`; ca năm `abc` ở dòng 4 chứa `dòng 4`; `go vet` sạch
  - [x] Bài 2 – FileStore: nạp khi khởi động, lưu khi thoát
    - [x] (a) `LoadFile(path)`: file chưa tồn tại trả catalog rỗng, lỗi khác trả lỗi
    - [x] (b) `SaveFile(path, books)` dùng `os.Create`, trả cả lỗi của `Close` bằng named result
    - [x] (c) CLI nạp `data/books.csv` vào `MemoryStore`, lệnh `quit` lưu lại (thêm lệnh `add` để thêm sách)
    - [x] (d) Lệnh `report` ghi `data/report.txt` qua `bufio.Writer` + `fmt.Fprintln`, kết thúc bằng `Flush`
    - [x] Yêu cầu kiểm chứng: xoá `data/books.csv` thì `list` rỗng; thêm sách, `quit`, chạy lại `list` thấy sách; `wc -l data/report.txt` bằng số sách; `TestLoadSave` PASS
  - [x] Bài 3 – Nhập sách từ nhiều file và sao lưu
    - [x] (a) `FindCSV(root)` bằng `filepath.WalkDir`, bỏ qua thư mục bắt đầu bằng dấu chấm
    - [x] (b) Lệnh `import <thư-mục>` đọc từng file bằng `ReadBooks`, trùng ISBN thì cộng `Copies`/`Available`
    - [x] (c) Nhập xong một file thì sao lưu sang `data/backup/` bằng `CopyFile` (`io.Copy`, `os.MkdirAll`)
    - [x] (d) Mỗi file mở trong một hàm riêng để `defer Close` chạy sau từng file
    - [x] Yêu cầu kiểm chứng: `import data/import` in `đã nhập 2 sách từ 2 file`; `data/backup` có đúng `a.csv`, `b.csv`; `cmp` không in gì
- [x] Bài tập Tầng B (Nhóm B)
  - [x] Bài 4 – os.Root và ghi nguyên tử cho FileStore
    - [x] (a) Lệnh `import <tên>` chỉ mở file bên trong `data/` qua `os.OpenRoot` và `root.ReadFile`
    - [x] (b) `SaveFile` ghi bằng `WriteFileAtomic` (file tạm cùng thư mục, `Chmod 0o644`, `Sync`, `Close`, `Rename`)
    - [x] (c) Test giả lập lỗi: thư mục không tồn tại, thư mục chỉ đọc, file cũ không đổi và không còn `.tmp-*`
    - [x] Yêu cầu kiểm chứng: `import ../go.mod` in `path escapes from parent`; link trong `data/` trỏ ra ngoài bị từ chối (thử bằng junction trên Windows); ghi lỗi thì `books.csv` giữ nguyên; `ls -l data/books.csv` cho `-rw-r--r--`
  - [x] Bài 5 – Dữ liệu mẫu nhúng và lệnh init
    - [x] (a) `internal/store/seed/books.csv` (5 sách) nhúng bằng `//go:embed seed`
    - [x] (b) Lệnh `init` tạo `data/` và `books.csv` với `O_WRONLY|O_CREATE|O_EXCL`, chép bằng `io.Copy`
    - [x] (c) File đã tồn tại thì in thông báo, không ghi đè
    - [x] (d) Build binary, chạy ở thư mục trống
    - [x] Yêu cầu kiểm chứng: `golib init` tạo file 6 dòng; lần hai in `data/books.csv đã tồn tại, bỏ qua`, `md5sum` không đổi; chạy được khi không có `internal/`
- [x] Đối chiếu đúng Yêu cầu kiểm chứng (output lệnh, `go test`, `curl`)
- [x] `gofmt -l .` sạch, `go vet ./...` sạch, `go test ./...` pass
- [x] Học cùng AI và tự đánh giá
- [x] Commit và push

## Bài 11 – Làm việc với package time (2 giờ)

- Thực hành GoLib: Hạn trả 14 ngày, phí trễ hạn, múi giờ `Asia/Ho_Chi_Minh`, Ticker
- [x] Kiến thức nền tảng (Tầng A)
- [x] Kiến thức nâng cao (Tầng B, Nhóm B)
- [x] Kiểm tra nhanh
- [x] Bài tập Tầng A (`bai11`)
  - [x] Bài 1 – Hạn trả và phí trễ hạn
    - [x] (a) `internal/catalog/due.go` dùng lại `LoanDays`, `LateFeePerDay`, `MaxLateFee`, `LateFee`; biến `VN` nạp bằng `time.LoadLocation`
    - [x] (b) `DueDate`, `LateDays` tính theo ngày lịch Việt Nam, không dùng `Truncate(24*time.Hour)`
    - [x] (c) Test bảng 5 ca, có ca `17:30 UTC` ngày hạn
    - [x] (d) `go vet` và `go test`
    - [x] Yêu cầu kiểm chứng: `go test ./internal/catalog -run TestLateFee -v` PASS; 0 ngày/0 đ, 1/5000, 3/15000, 30/100000, ca UTC 17:30 là 1 ngày/5000 đ
  - [x] Bài 2 – Ngày tháng trên CLI
    - [x] (a) Cờ `--date YYYY-MM-DD` cho `borrow` và `return`, không có cờ thì dùng `time.Now()`
    - [x] (b) Parse bằng `time.ParseInLocation(time.DateOnly, s, VN)`, lỗi thì không đổi dữ liệu
    - [x] (c) In phiếu với ngày `02/01/2006`, giờ `15:04`
    - [x] (d) Lệnh `overdue` liệt kê phiếu chưa trả đã quá hạn kèm số ngày trễ
    - [x] Yêu cầu kiểm chứng: `borrow 1 --date 2026-10-08` in hạn trả `22/10/2026`; `return 1 --date 2026-10-25` in `trễ 3 ngày, phí 15000 đ`; `return 1 --date 2026-13-01` in `month out of range`, phiếu vẫn chưa trả
- [x] Bài tập Tầng B (Nhóm B)
  - [x] Bài 3 – Nhắc hạn bằng Ticker và test với đồng hồ giả
    - [x] (a) `Loop(ctx, every, check)` dùng `time.NewTicker` và `DueSoon(due, now, within)` (`internal/remind`)
    - [x] (b) CLI chạy `Loop` ở goroutine riêng với cờ `--remind-every`, log bằng `slog.Info`, ctx từ `signal.NotifyContext`
    - [x] (c) `TestLoop` bằng `synctest.Test` (3 lần gọi sau 3h01m), test bảng `TestDueSoon`
    - [x] (d) Chạy test với `-race`
    - [x] Yêu cầu kiểm chứng: `TestLoop`, `TestDueSoon` PASS với `-race`, `TestLoop` dưới 1 giây; log `msg="sắp đến hạn"` mỗi 2 giây khi có phiếu sắp đến hạn; tín hiệu ngắt làm chương trình thoát mã 0
- [x] Đối chiếu đúng Yêu cầu kiểm chứng (output lệnh, `go test`, `curl`)
- [x] `gofmt -l .` sạch, `go vet ./...` sạch, `go test ./...` pass
- [x] Học cùng AI và tự đánh giá
- [x] Commit và push

## Bài 12 – net/http: server & client (2 giờ)

- Thực hành GoLib: `cmd/golib-api`: `GET /health`, `GET /books`, timeout, graceful shutdown
- [x] Kiến thức nền tảng (Tầng A)
- [x] Kiến thức nâng cao (Tầng B, Nhóm B)
- [x] Kiểm tra nhanh
- [x] Bài tập Tầng A (`bai12`)
  - [x] Bài 1 – Khung golib-api: `/health`, `GET /books`, timeout và tắt êm
    - [x] (a) `internal/httpapi`: `NewMux(store.Store)` với `GET /health` và `GET /books` (`id`, `title`, `author`, `available`) qua helper `writeJSON`
    - [x] (b) `NewServer(addr, h)` đặt đủ `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout`, `MaxHeaderBytes`
    - [x] (c) `Run(ctx, srv)` và `cmd/golib-api/main.go` dùng `signal.NotifyContext`
    - [x] (d) Route tạm `GET /debug/slow` ngủ 3 giây rồi trả `done`
    - [x] Yêu cầu kiểm chứng: `curl -i localhost:8080/health` trả `HTTP/1.1 200 OK`, `Content-Type: application/json`, body `{"status":"ok"}`; `POST` trả `405` kèm `Allow: GET, HEAD`; nhấn Ctrl+C khi `/debug/slow` đang chạy: curl vẫn in `done`, server in `đã tắt êm`, mã thoát 0
  - [x] Bài 2 – Client có timeout và bộ test httptest
    - [x] (a) `internal/apiclient`: `ListBooks(baseURL)` dùng một `http.Client{Timeout: 5 * time.Second}` dùng chung, đóng body, kiểm `StatusCode`
    - [x] (b) Lệnh `remote-list --api http://localhost:8080` in danh sách sách lấy từ server
    - [x] (c) `TestHealth` (NewRecorder), `TestBooksOverNetwork` (NewServer); test client với server trả 404 và handler ngủ lâu hơn timeout 200ms
    - [x] (d) Chạy toàn bộ test với `-race`
    - [x] Yêu cầu kiểm chứng: `go test ./internal/... -race -v` PASS; test 404 nhận lỗi chứa `404 Not Found`, test timeout chứa `Client.Timeout exceeded` và xong dưới 1 giây; `remote-list` in đủ 5 sách khi server chạy, in lỗi `connection refused` khi server tắt (Windows trả `connectex: ... actively refused it` nên `ListBooks` thêm cụm này vào đầu lỗi)
- [x] Bài tập Tầng B (Nhóm B)
  - [x] Bài 3 – Request gắn context và chống CSRF
    - [x] (a) `Health(ctx, client, url)` bằng `http.NewRequestWithContext` (thời hạn 2 giây) và `NewClient()` dựa trên `DefaultTransport.Clone()` (`internal/httpapi/client.go`)
    - [x] (b) `TestHealthCtx`: server giả ngủ 3 giây, lỗi thoả `errors.Is(err, context.DeadlineExceeded)` sau khoảng 2 giây
    - [x] (c) `POST /admin/reload` nạp lại `data/books.csv`; `NewHandler` bọc toàn bộ mux bằng `http.CrossOriginProtection` với trusted origin `https://admin.golib.example`; `MemoryStore` thêm `sync.RWMutex` và `Replace` vì reload ghi trong lúc request khác đang đọc
    - [x] (d) `TestCSRF` dạng bảng: 4 ca của đề và ca `GET /books` cross-site
    - [x] Yêu cầu kiểm chứng: `go test ./internal/httpapi -run "TestHealthCtx|TestCSRF" -v` PASS với mã lần lượt 403, 200, 200, 200; `curl` POST kèm `Sec-Fetch-Site: cross-site` trả `403 Forbidden`, bỏ header thì 200; `GET /books` kèm header đó vẫn 200
- [x] Đối chiếu đúng Yêu cầu kiểm chứng (output lệnh, `go test`, `curl`)
- [x] `gofmt -l .` sạch, `go vet ./...` sạch, `go test ./...` pass
- [x] Học cùng AI và tự đánh giá
- [x] Commit và push

## Bài 13 – Routing & middleware (4 giờ)

- Thực hành GoLib: `GET /books/{id}`, `POST /books`, `POST /loans`, middleware, API key
- [x] Kiến thức nền tảng (Tầng A)
- [x] Kiến thức nâng cao (Tầng B, Nhóm B)
- [x] Kiểm tra nhanh
- [x] Bài tập Tầng A (`bai13`)
  - [x] Bài 1 – Bộ route GoLib với ServeMux Go 1.22+
    - [x] (a) `internal/httpapi`: struct `API` giữ `Store` (`MemoryStore` nạp sẵn 3 sách, ID 1–3) và logger `slog`
    - [x] (b) `Routes()` đăng ký `GET /health`, `GET /books`, `GET /books/{id}`, `POST /books`, `POST /loans`
    - [x] (c) `getBook` đọc `r.PathValue("id")`: 400 khi id không phải số nguyên dương, 404 khi `ErrNotFound`
    - [x] (d) `createBook` trả 201 kèm `Location: /books/<id>`, 409 khi ISBN trùng
    - [x] (e) `cmd/golib-api` chạy cổng 8080 với `ReadHeaderTimeout`
    - [x] Yêu cầu kiểm chứng: `/books/1` trả 200, `/books/abc` 400, `/books/99` 404, `DELETE /books/1` 405 kèm `Allow: GET, HEAD`, `/authors` 404; `POST /books` trả 201 với `Location: /books/4` (chạy sau Bài 3 nên kèm API key)
  - [x] Bài 2 – Middleware logging và recover
    - [x] (a) `statusRecorder` (có `Unwrap`) và `logging` ghi `method`, `path`, `status`, `duration`
    - [x] (b) `recoverer` trả 500 `{"error":"internal error"}`, panic lại với `http.ErrAbortHandler`
    - [x] (c) Route tạm `GET /debug/panic`
    - [x] (d) Ghép bằng `Chain(mux, a.logging, a.recoverer, csrf.Handler)`, lớp CSRF của Bài 12 nằm trong cùng
    - [x] Yêu cầu kiểm chứng: mỗi request một dòng `level=INFO msg=request ...`; `/debug/panic` trả 500, log có `level=ERROR msg=panic value=boom` và `status=500`; sau đó `/health` vẫn trả 200
  - [x] Bài 3 – Xác thực API key và bạn đọc trong context
    - [x] (a) Map key sang ID bạn đọc (`k-alice` là 1, `k-bob` là 2), khai báo trong `cmd/golib-api/main.go`
    - [x] (b) `requireKey` dùng `subtle.ConstantTimeCompare` và `context.WithValue` với khoá kiểu `ctxKey`
    - [x] (c) Chỉ bọc `POST /books` và `POST /loans`; `createLoan` lấy ID bằng `MemberID(r.Context())`
    - [x] (d) `ErrNoCopies`, `ErrLimitReached` sang 409, `ErrNotFound` sang 404
    - [x] Yêu cầu kiểm chứng: `POST /loans` không key trả 401, có key trả 201 với `"MemberID":1`, cuốn thứ 4 trả 409 `{"error":"loan limit reached"}`; `GET /books` không key vẫn 200
- [x] Bài tập Tầng B (Nhóm B)
  - [x] Bài 4 – Test toàn bộ router bằng httptest
    - [x] (a) Helper `newTestAPI(t)`: `MemoryStore` có 3 sách cố định, logger ghi vào `bytes.Buffer`
    - [x] (b) `TestRoutes` dạng bảng, 29 case: 200, 201 (kiểm `Location`), 204, 400, 401, 404, 405 (kiểm `Allow`), 409, 500 do panic
    - [x] (c) `TestLoggingRecoverer` kiểm buffer log có `status=500` cho request panic
    - [x] (d) Chạy với race detector và đo độ phủ
    - [x] Yêu cầu kiểm chứng: `go test -race -cover ./internal/httpapi/` in `ok`, `coverage: 94.4%`; đổi thứ tự thành `a.recoverer, a.logging` thì `TestLoggingRecoverer/panic` FAIL
  - [x] Bài 5 – Sub-mux admin và phiên bản router dùng chi
    - [x] (a) Mux con `admin` (`GET /stats`, `DELETE /books/{id}`) bọc `requireKey`, gắn vào `/admin/` bằng `http.StripPrefix`; `Store` thêm `Delete`
    - [x] (b) Server admin chỉ nghe `127.0.0.1:9090` bên cạnh server public `:8080`, Ctrl+C tắt êm cả hai
    - [x] (c) `ChiRoutes()` dùng chi v5 với cùng handler và middleware
    - [x] (d) `TestRoutes` chạy cùng bảng cho `std/...` và `chi/...`, case khác nhau ghi ở `chiStatus`, `chiHeader`
    - [x] Yêu cầu kiểm chứng: `/admin/stats` có key trả 200, không key 401, `POST` 405; cả hai nhánh `std` và `chi` PASS, riêng chi trả `Allow: GET` và `HEAD` 405
- [x] Đối chiếu đúng Yêu cầu kiểm chứng (output lệnh, `go test`, `curl`)
- [x] `gofmt -l .` sạch, `go vet ./...` sạch, `go test ./...` pass
- [x] Học cùng AI và tự đánh giá
- [x] Commit và push

## Bài 14 – Làm việc với JSON (4 giờ)

- Thực hành GoLib: Struct tag, `omitzero`, Decoder chặt, lỗi 400/415/422, json/v2
- [x] Kiến thức nền tảng (Tầng A)
- [x] Kiến thức nâng cao (Tầng B, Nhóm B)
- [x] Kiểm tra nhanh
- [x] Bài tập Tầng A (`bai14`)
  - [x] Bài 1 – Book và Loan ra JSON với struct tag
    - [x] (a) Tag `snake_case` cho `Book` (`author` `omitempty`, `year` `omitzero`); `LoanJSON` có `returned_at` kiểu `*time.Time` và `omitempty`
    - [x] (b) `MarshalText`/`UnmarshalText` cho `Genre`: `fiction|science|history|tech`
    - [x] (c) `TestBookJSON` so sánh chuỗi JSON chính xác: sách đủ trường, sách thiếu author và year, phiếu chưa trả, phiếu đã trả
    - [x] (d) `go vet` kiểm tra tag
    - [x] Yêu cầu kiểm chứng: `go test ./internal/httpapi/ -run TestBookJSON -v` PASS, JSON sách đủ trường đúng như đề; `go vet` không in gì (trừ `cmd/checkisbn` cần module `isbn` qua `go.work`)
  - [x] Bài 2 – POST /books đọc JSON chặt chẽ
    - [x] (a) `decodeJSON`, `badJSON`, `writeJSON`, `writeError` (`internal/httpapi/json.go`, `httpapi.go`)
    - [x] (b) DTO `createBookReq` và `validate()` trả map lỗi theo field
    - [x] (c) Nối vào route `POST /books`, vẫn cần API key
    - [x] (d) Thử bằng curl đủ 6 trường hợp
    - [x] Yêu cầu kiểm chứng: hợp lệ 201 có `Location`; thiếu header 415; `{"isbn":"1",}` 400 `JSON sai cú pháp ở byte 13`; thêm `"id":5` 400 `unknown field "id"`; vi phạm quy tắc 422 với `fields` gồm `isbn`, `title`, `copies`; body 2 MiB 413
  - [x] Bài 3 – Kiểu Date cho hạn trả và phong bì sự kiện
    - [x] (a) Kiểu `Date` với `MarshalJSON`/`UnmarshalJSON` theo `time.DateOnly`
    - [x] (b) `POST /loans` trả `LoanJSON` có `due_at` là ngày mượn cộng 14 ngày
    - [x] (c) `POST /events` nhận phong bì với `json.RawMessage`, xử lý `book.created` và `loan.returned`
    - [x] (d) Event lạ hoặc ngày sai định dạng trả 422 kèm thông điệp
    - [x] Yêu cầu kiểm chứng: mượn ngày 2026-10-08 có `"due_at":"2026-10-22"` (`TestLoanDueAt`, giờ cố định); `loan.returned` trả 200 `{"result":"trả phiếu 42"}`; loại `x` trả 422 `loại event lạ: "x"`; `due_at` dạng `22/10/2026` báo lỗi chứa `YYYY-MM-DD`
- [x] Bài tập Tầng B (Nhóm B)
  - [x] Bài 4 – So sánh v1 và encoding/json/v2
    - [x] (a) `go.mod` đã là `go 1.27.4`, không phải nâng
    - [x] (b) `decodeJSONv2` dùng `json.UnmarshalRead` với `json.RejectUnknownMembers(true)`; `badJSON` nhận thêm `*jsontext.SyntacticError` và `*json.SemanticError` (400), `*http.MaxBytesError` (413)
    - [x] (c) `TestV1vsV2`: khớp hoa thường, slice nil, khoá trùng, `omitempty` với số 0, `time.Duration`
    - [x] (d) Subtest chứng minh `json.Marshal(v, jsonv1.DefaultOptionsV1())` giống v1
    - [x] Yêu cầu kiểm chứng: `go vet` không cảnh báo `requires go1.27`; `TestV1vsV2` PASS cả 6 subtest; `TestCreateBookJSON` chạy với `decodeJSONv2` vẫn ra 201/400/413/415/422
  - [x] Bài 5 – Nhập 100.000 đầu sách bằng streaming
    - [x] (a) `cmd/genbooks` sinh `books_100k.json` (11 MB, không commit)
    - [x] (b) `importBooks` dùng `Token`/`More`/`Decode`, route `POST /books/import` giới hạn 50 MiB, cần API key
    - [x] (c) Trả `{"imported": n}`; phần tử lỗi thì 400 kèm chỉ số và không nhập sách nào
    - [x] (d) `BenchmarkImport`, 100.000 sách: streaming 117 ms, 19 MB cấp phát; đọc cả body rồi `Unmarshal` 80 ms, 71 MB
    - [x] Yêu cầu kiểm chứng: `curl --data-binary @books_100k.json` trả 200 `{"imported":100000}`; phần tử thứ hai `{"id":"x"}` trả 400 bắt đầu bằng `phần tử 1:`; `go test -run TestImport -v` PASS
- [x] Đối chiếu đúng Yêu cầu kiểm chứng (output lệnh, `go test`, `curl`)
- [x] `gofmt -l .` sạch, `go vet ./...` sạch, `go test ./...` pass
- [x] Học cùng AI và tự đánh giá
- [x] Commit và push

## Bài 15 – Làm việc với database (5 giờ)

- Thực hành GoLib: PostgreSQL + `database/sql` (pgx), transaction mượn sách, `PGStore`
- [ ] Kiến thức nền tảng (Tầng A)
- [ ] Kiến thức nâng cao (Tầng B, Nhóm B)
- [ ] Kiểm tra nhanh
- [ ] Bài tập Tầng A (`bai15`)
  - [ ] Bài 1 – Kết nối PostgreSQL và tạo schema
    - [ ] (a) Dựng container `golib-db` (máy chưa cài Docker, đang dùng PostgreSQL 16.11 bản portable)
    - [x] (b) `store.OpenDB` đặt pool (10, 10, 30 phút, 5 phút) và `PingContext` timeout 5 giây
    - [x] (c) `migrations/001_init.sql` tạo `books`, `members`, `loans`, áp dụng bằng psql
    - [x] (d) `GET /health` gọi `PingContext`, trả 503 khi database không phản hồi
    - [x] Yêu cầu kiểm chứng (dùng `psql`, `pg_ctl stop` thay lệnh docker): `\dt` liệt kê 3 bảng; `/health` trả 200 `{"db":"up","status":"ok"}`, tắt database thì 503 `{"db":"down","status":"degraded"}`; khởi động API khi database tắt thì dừng với `ping db: ...`
  - [x] Bài 2 – PGStore: thêm, đọc, liệt kê sách
    - [x] (a) `AddBook` (`RETURNING id`, mã `23505` sang `ErrDuplicate`), `GetBook` (`sql.ErrNoRows` sang `ErrNotFound`), `ListBooks` (`defer rows.Close`, `rows.Err`)
    - [x] (b) `var _ Store = (*PGStore)(nil)`; `Store` đổi sang method nhận `ctx` và trả `error`
    - [x] (c) `cmd/golib-api/main.go` dùng `PGStore`, đọc DSN từ `DATABASE_URL`
    - [x] (d) Gọi API bằng curl rồi khởi động lại server
    - [x] Yêu cầu kiểm chứng: `POST /books` cùng ISBN hai lần trả 201 rồi 409; `/books/99` trả 404; chạy lại API vẫn còn sách; `SELECT id, isbn, available FROM books` khớp JSON
  - [x] Bài 3 – Transaction mượn sách
    - [x] (a) Tạo 2 bạn đọc bằng psql
    - [x] (b) `Borrow` với `BeginTx`, `defer tx.Rollback()`, `FOR UPDATE`, `UPDATE ... WHERE available > 0`, `RETURNING id`, `Commit`
    - [x] (c) `POST /loans` gọi `PGStore.Borrow`
    - [x] (d) Thử mượn thành công, hết bản, cuốn thứ 4, sách không tồn tại
    - [x] Yêu cầu kiểm chứng: mượn hợp lệ trả 201, `available` giảm 1, `due_at - borrowed_at` là 14 ngày; hết bản 409 `no copies available`; cuốn thứ 4 409 `loan limit reached` và `available` không đổi; `book_id` 99 trả 404; `count(*)` của `loans` chỉ tăng khi mượn thành công
- [ ] Bài tập Tầng B (Nhóm B)
  - [ ] Bài 4 – Test với PostgreSQL thật và mượn đồng thời
    - [ ] (a) Container test ở cổng 5433 (máy chưa cài Docker, đang dùng PostgreSQL 16.11 bản portable ở cổng 5433), đặt `GOLIB_TEST_DATABASE_URL`
    - [x] (b) Helper `testDB` (Skip khi thiếu biến, `Migrate`, `TRUNCATE`); test `AddBook`/`GetBook`/`ListBooks` là `TestStoreBooks/pg`
    - [x] (c) `TestConcurrentBorrow` (10 bạn đọc, 1 sách 3 bản) và `TestConcurrentSameMember` (1 bạn đọc, 6 sách) dùng `wg.Go`
    - [x] (d) Bỏ `FOR UPDATE`, chạy 5 lần: `TestConcurrentSameMember` FAIL cả 5 (6 phiếu thay vì 3), `TestConcurrentBorrow` vẫn PASS nhờ `UPDATE ... WHERE available > 0`; đã khôi phục
    - [x] Yêu cầu kiểm chứng: `go test -race -count=1 -p 1 ./internal/store/` PASS; chưa đặt biến môi trường thì các test PostgreSQL SKIP; bỏ `FOR UPDATE` thì `TestConcurrentSameMember` FAIL
  - [x] Bài 5 – Nhập sách bằng prepared statement, sql.Null và migration có phiên bản
    - [x] (a) `Migrate` với `embed` và `schema_migrations`; `002_loans_book_idx.sql` tạo index `loans (book_id)`
    - [x] (b) `ImportBooks` dùng `tx.PrepareContext`, nối vào `POST /books/import`
    - [x] (c) `year` cho phép NULL, đọc/ghi bằng `sql.Null[int]`, JSON bỏ khoá `year` khi NULL
    - [x] (d) Chạy `Migrate` hai lần liên tiếp và nhập file có ISBN trùng ở phần tử thứ 3
    - [x] Yêu cầu kiểm chứng: `schema_migrations` có đúng 1, 2 sau cả hai lần chạy; `\di` có `loans_book_idx`; file trùng trả 400 có `sách thứ 2` và `SQLSTATE 23505`, `count(*)` của `books` không đổi; sách có `year` NULL trả JSON không có khoá `year`
- [ ] Đối chiếu đúng Yêu cầu kiểm chứng (output lệnh, `go test`, `curl`)
- [ ] `gofmt -l .` sạch, `go vet ./...` sạch, `go test ./...` pass
- [ ] Học cùng AI và tự đánh giá
- [ ] Commit và push

## Tiêu chí hoàn thành học phần

- [ ] Nhóm A: đạt tiêu chí Tầng A của 15 bài; CLI chạy đủ `list`, `borrow`, `return`, `quit`; HTTP API đủ endpoint mục 2.6; `go vet ./...` sạch, `go test ./...` pass
- [ ] Nhóm B: thêm `go test -race ./...` sạch, test tầng store với PostgreSQL thật, dùng được ít nhất một tính năng Go 1.25–1.27 đúng chỗ

## Ghi chú trong quá trình học

<!-- Ghi lại lỗi hay gặp, điều mới học được, câu hỏi cần hỏi Trainer -->
