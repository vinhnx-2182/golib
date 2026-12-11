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
- [ ] Kiến thức nền tảng (Tầng A)
- [ ] Kiến thức nâng cao (Tầng B, Nhóm B)
- [ ] Kiểm tra nhanh
- [ ] Bài tập Tầng A (`bai3`: chi tiết bài tập ghi thêm khi nhận đề)
- [x] Bài tập Tầng B (Nhóm B – Toolchain, build chéo và nhúng phiên bản)
  - [x] (a) `go mod edit -go=1.26.0`, rồi `go get go@1.27.0` và xem lại `go.mod`
  - [x] (b) Cài `go1.26.8` qua `golang.org/dl`, chạy `go1.26.8 version`, `go1.26.8 test ./...` và `GOTOOLCHAIN=local go1.26.8 test ./...`
  - [x] (c) Build với `-ldflags "-X main.version=0.2.0"`
  - [x] (d) Build chéo Windows amd64 ra `bin/golib.exe`, kiểm tra bằng `go version -m`
- [x] Đối chiếu đúng Yêu cầu kiểm chứng: `go get` in `go: upgraded go 1.26.0 => 1.27.0`, `go.mod` có `go 1.27.0` và không có dòng `toolchain`; `go1.26.8 test ./...` vẫn pass (tự chuyển toolchain), với `GOTOOLCHAIN=local` thì báo `go.mod requires go >= 1.27.0 (running go 1.26.8; GOTOOLCHAIN=local)`; `./bin/golib` in `GoLib v0.2.0`; `go version -m bin/golib.exe` in `bin/golib.exe: go1.27.x` và có `build GOOS=windows`
- [x] `gofmt -l .` sạch, `go vet ./...` sạch, `go test ./...` pass
- [ ] Học cùng AI và tự đánh giá
- [x] Commit và push

## Bài 4 – Điều khiển luồng (2 giờ)

- Thực hành GoLib: Vòng lặp menu CLI `list|borrow|return|quit`, `switch`, labeled break
- [ ] Kiến thức nền tảng (Tầng A)
- [ ] Kiến thức nâng cao (Tầng B, Nhóm B)
- [ ] Kiểm tra nhanh
- [ ] Bài tập Tầng A (`bai4`: chi tiết bài tập ghi thêm khi nhận đề)
- [ ] Bài tập Tầng B (Nhóm B)
- [ ] Đối chiếu đúng Yêu cầu kiểm chứng (output lệnh, `go test`, `curl`)
- [ ] `gofmt -l .` sạch, `go vet ./...` sạch, `go test ./...` pass
- [ ] Học cùng AI và tự đánh giá
- [ ] Commit và push

## Bài 5 – Generics (2 giờ)

- Thực hành GoLib: `Filter`, `Map`, `Max[T cmp.Ordered]`, `Repo[K, V]`, generic method
- [ ] Kiến thức nền tảng (Tầng A)
- [ ] Kiến thức nâng cao (Tầng B, Nhóm B)
- [ ] Kiểm tra nhanh
- [ ] Bài tập Tầng A (`bai5`: chi tiết bài tập ghi thêm khi nhận đề)
- [ ] Bài tập Tầng B (Nhóm B)
- [ ] Đối chiếu đúng Yêu cầu kiểm chứng (output lệnh, `go test`, `curl`)
- [ ] `gofmt -l .` sạch, `go vet ./...` sạch, `go test ./...` pass
- [ ] Học cùng AI và tự đánh giá
- [ ] Commit và push

## Bài 6 – Cấu trúc dữ liệu: array, slice, map, struct (4 giờ)

- Thực hành GoLib: Catalog bằng slice/map/struct: thêm, xoá, tìm, sắp xếp, nhóm theo Genre
- [ ] Kiến thức nền tảng (Tầng A)
- [ ] Kiến thức nâng cao (Tầng B, Nhóm B)
- [ ] Kiểm tra nhanh
- [ ] Bài tập Tầng A (`bai6`: chi tiết bài tập ghi thêm khi nhận đề)
- [ ] Bài tập Tầng B (Nhóm B)
- [ ] Đối chiếu đúng Yêu cầu kiểm chứng (output lệnh, `go test`, `curl`)
- [ ] `gofmt -l .` sạch, `go vet ./...` sạch, `go test ./...` pass
- [ ] Học cùng AI và tự đánh giá
- [ ] Commit và push

## Bài 7 – Method & interface (4 giờ)

- Thực hành GoLib: Method cho Book/Loan, `Store` interface, `MemoryStore`, `Stringer`
- [ ] Kiến thức nền tảng (Tầng A)
- [ ] Kiến thức nâng cao (Tầng B, Nhóm B)
- [ ] Kiểm tra nhanh
- [ ] Bài tập Tầng A (`bai7`: chi tiết bài tập ghi thêm khi nhận đề)
- [ ] Bài tập Tầng B (Nhóm B)
- [ ] Đối chiếu đúng Yêu cầu kiểm chứng (output lệnh, `go test`, `curl`)
- [ ] `gofmt -l .` sạch, `go vet ./...` sạch, `go test ./...` pass
- [ ] Học cùng AI và tự đánh giá
- [ ] Commit và push

## Bài 8 – Xử lý lỗi (4 giờ)

- Thực hành GoLib: `ErrNotFound`, `ErrNoCopies`, `ErrLimitReached`, `%w`, `errors.Is/As`
- [ ] Kiến thức nền tảng (Tầng A)
- [ ] Kiến thức nâng cao (Tầng B, Nhóm B)
- [ ] Kiểm tra nhanh
- [ ] Bài tập Tầng A (`bai8`: chi tiết bài tập ghi thêm khi nhận đề)
- [ ] Bài tập Tầng B (Nhóm B)
- [ ] Đối chiếu đúng Yêu cầu kiểm chứng (output lệnh, `go test`, `curl`)
- [ ] `gofmt -l .` sạch, `go vet ./...` sạch, `go test ./...` pass
- [ ] Học cùng AI và tự đánh giá
- [ ] Commit và push

## Bài 9 – Concurrency (đồng thời) (4 giờ)

- Thực hành GoLib: Nhập sách đồng thời: goroutine, channel, worker pool, `context`, `-race`
- [ ] Kiến thức nền tảng (Tầng A)
- [ ] Kiến thức nâng cao (Tầng B, Nhóm B)
- [ ] Kiểm tra nhanh
- [ ] Bài tập Tầng A (`bai9`: chi tiết bài tập ghi thêm khi nhận đề)
- [ ] Bài tập Tầng B (Nhóm B)
- [ ] Đối chiếu đúng Yêu cầu kiểm chứng (output lệnh, `go test`, `curl`)
- [ ] `gofmt -l .` sạch, `go vet ./...` sạch, `go test ./...` pass
- [ ] Học cùng AI và tự đánh giá
- [ ] Commit và push

## Bài 10 – Làm việc với I/O và file (4 giờ)

- Thực hành GoLib: Đọc/ghi `data/books.csv`, `bufio`, `WalkDir`, `os.Root`, `embed`
- [ ] Kiến thức nền tảng (Tầng A)
- [ ] Kiến thức nâng cao (Tầng B, Nhóm B)
- [ ] Kiểm tra nhanh
- [ ] Bài tập Tầng A (`bai10`: chi tiết bài tập ghi thêm khi nhận đề)
- [ ] Bài tập Tầng B (Nhóm B)
- [ ] Đối chiếu đúng Yêu cầu kiểm chứng (output lệnh, `go test`, `curl`)
- [ ] `gofmt -l .` sạch, `go vet ./...` sạch, `go test ./...` pass
- [ ] Học cùng AI và tự đánh giá
- [ ] Commit và push

## Bài 11 – Làm việc với package time (2 giờ)

- Thực hành GoLib: Hạn trả 14 ngày, phí trễ hạn, múi giờ `Asia/Ho_Chi_Minh`, Ticker
- [ ] Kiến thức nền tảng (Tầng A)
- [ ] Kiến thức nâng cao (Tầng B, Nhóm B)
- [ ] Kiểm tra nhanh
- [ ] Bài tập Tầng A (`bai11`: chi tiết bài tập ghi thêm khi nhận đề)
- [ ] Bài tập Tầng B (Nhóm B)
- [ ] Đối chiếu đúng Yêu cầu kiểm chứng (output lệnh, `go test`, `curl`)
- [ ] `gofmt -l .` sạch, `go vet ./...` sạch, `go test ./...` pass
- [ ] Học cùng AI và tự đánh giá
- [ ] Commit và push

## Bài 12 – net/http: server & client (2 giờ)

- Thực hành GoLib: `cmd/golib-api`: `GET /health`, `GET /books`, timeout, graceful shutdown
- [ ] Kiến thức nền tảng (Tầng A)
- [ ] Kiến thức nâng cao (Tầng B, Nhóm B)
- [ ] Kiểm tra nhanh
- [ ] Bài tập Tầng A (`bai12`: chi tiết bài tập ghi thêm khi nhận đề)
- [ ] Bài tập Tầng B (Nhóm B)
- [ ] Đối chiếu đúng Yêu cầu kiểm chứng (output lệnh, `go test`, `curl`)
- [ ] `gofmt -l .` sạch, `go vet ./...` sạch, `go test ./...` pass
- [ ] Học cùng AI và tự đánh giá
- [ ] Commit và push

## Bài 13 – Routing & middleware (4 giờ)

- Thực hành GoLib: `GET /books/{id}`, `POST /books`, `POST /loans`, middleware, API key
- [ ] Kiến thức nền tảng (Tầng A)
- [ ] Kiến thức nâng cao (Tầng B, Nhóm B)
- [ ] Kiểm tra nhanh
- [ ] Bài tập Tầng A (`bai13`: chi tiết bài tập ghi thêm khi nhận đề)
- [ ] Bài tập Tầng B (Nhóm B)
- [ ] Đối chiếu đúng Yêu cầu kiểm chứng (output lệnh, `go test`, `curl`)
- [ ] `gofmt -l .` sạch, `go vet ./...` sạch, `go test ./...` pass
- [ ] Học cùng AI và tự đánh giá
- [ ] Commit và push

## Bài 14 – Làm việc với JSON (4 giờ)

- Thực hành GoLib: Struct tag, `omitzero`, Decoder chặt, lỗi 400/415/422, json/v2
- [ ] Kiến thức nền tảng (Tầng A)
- [ ] Kiến thức nâng cao (Tầng B, Nhóm B)
- [ ] Kiểm tra nhanh
- [ ] Bài tập Tầng A (`bai14`: chi tiết bài tập ghi thêm khi nhận đề)
- [ ] Bài tập Tầng B (Nhóm B)
- [ ] Đối chiếu đúng Yêu cầu kiểm chứng (output lệnh, `go test`, `curl`)
- [ ] `gofmt -l .` sạch, `go vet ./...` sạch, `go test ./...` pass
- [ ] Học cùng AI và tự đánh giá
- [ ] Commit và push

## Bài 15 – Làm việc với database (5 giờ)

- Thực hành GoLib: PostgreSQL + `database/sql` (pgx), transaction mượn sách, `PGStore`
- [ ] Kiến thức nền tảng (Tầng A)
- [ ] Kiến thức nâng cao (Tầng B, Nhóm B)
- [ ] Kiểm tra nhanh
- [ ] Bài tập Tầng A (`bai15`: chi tiết bài tập ghi thêm khi nhận đề)
- [ ] Bài tập Tầng B (Nhóm B)
- [ ] Đối chiếu đúng Yêu cầu kiểm chứng (output lệnh, `go test`, `curl`)
- [ ] `gofmt -l .` sạch, `go vet ./...` sạch, `go test ./...` pass
- [ ] Học cùng AI và tự đánh giá
- [ ] Commit và push

## Tiêu chí hoàn thành học phần

- [ ] Nhóm A: đạt tiêu chí Tầng A của 15 bài; CLI chạy đủ `list`, `borrow`, `return`, `quit`; HTTP API đủ endpoint mục 2.6; `go vet ./...` sạch, `go test ./...` pass
- [ ] Nhóm B: thêm `go test -race ./...` sạch, test tầng store với PostgreSQL thật, dùng được ít nhất một tính năng Go 1.25–1.27 đúng chỗ

## Ghi chú trong quá trình học

<!-- Ghi lại lỗi hay gặp, điều mới học được, câu hỏi cần hỏi Trainer -->
