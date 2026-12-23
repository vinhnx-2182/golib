# GoLib

Hệ thống quản lý thư viện sách (CLI + HTTP JSON API) — mini-project học phần Golang cơ bản.

## Cấu trúc

```
cmd/golib/        CLI (Bài 1–11)
cmd/golib-api/    HTTP API (Bài 12–15)
internal/catalog/ Book, Genre, nghiệp vụ mượn/trả
internal/store/   Store, MemoryStore, PGStore
internal/httpapi/ handler, router, middleware
data/books.csv    dữ liệu mẫu
```

## Lệnh kiểm chứng

```sh
gofmt -l .            # không in file nào
go vet ./...          # sạch
go test ./...         # pass
go test -race ./...   # Nhóm B: sạch
```

CLI menu (Bài 4): mỗi dòng một lệnh `list`, `borrow <isbn>`, `return <isbn>`, `fees`, `quit`:

```sh
printf 'borrow 9786041000002\nborrow 9786041000001\nreturn 9786041000001\nborrow 123\nhelp\nquit\nlist\n' | go run ./cmd/golib
# 7 dòng: GoLib v0.1 … tạm biệt (list sau quit không chạy); echo $? in 0
printf 'fees\nquit\n' | go run ./cmd/golib   # bảng phí 0–25 ngày, dòng cuối "25 ngày: 100000 đ"
go test -v ./internal/catalog                 # TestLateFeeSwitch: 6 subtest PASS
go test -run OnShelf -v ./internal/catalog   # Tầng B: iterator OnShelf/Indexed, break dừng sau 1 lần
printf 'list\nshelf\nquit\n' | go run ./cmd/golib   # shelf chỉ in sách còn trên kệ
```

Method & interface (Bài 7): `demo` và `describe` là hai lệnh minh hoạ của menu:

```sh
printf 'demo\nquit\n' | go run ./cmd/golib      # true, true, false, #1 Lập trình Go (2024) [Tech] 0/2, Genre(9)
printf 'describe\nquit\n' | go run ./cmd/golib  # 6 dòng Describe + "Available sau Borrow: 1"
go test -v ./internal/store                      # MemoryStore: Add/Get/Update/List, CountAvailable
go test ./internal/store -run TestReport -v      # Tầng B: Report dùng fakeReader, không cần MemoryStore
printf 'tech\nquit\n' | go run ./cmd/golib      # Tầng B: generic method Shelf.Map -> [Go Rust] [2015 2018]
```

Xử lý lỗi (Bài 8): `lend`, `validate`, `import` là ba lệnh minh hoạ của menu:

```sh
printf 'lend 99 1\nquit\n' | go run ./cmd/golib   # Không tìm thấy sách (ErrNotFound qua errors.Is)
go test ./internal/catalog -run TestBorrowErrors -v   # 4 test con: không có sách, hết bản, quá giới hạn, hợp lệ
printf 'validate\nquit\n' | go run ./cmd/golib   # 3 dòng lỗi từ errors.Join, trường lỗi đầu tiên là ISBN
printf 'import\nquit\n' | go run ./cmd/golib     # nhập 2/3 dòng, 1 lỗi (recover biến panic thành error)
printf 'lend 2 1\nquit\n' | go run ./cmd/golib   # Tầng B: LoanError, in book=2 (errors.AsType) và "Sách đã hết bản" (errors.Is)
printf 'trap\nquit\n' | go run ./cmd/golib      # Tầng B: nil có kiểu (validateBad) và errors.As với CodeError
go vet ./cmd/golib   # bỏ biến trung gian ở trap.go sẽ báo: %w wants operand of error type CodeError, not pointer type *CodeError
```

Concurrency (Bài 9):

```sh
printf 'import kho-a.csv kho-b.csv kho-c.csv\nquit\n' | go run ./cmd/golib   # 3 dòng "đang nhập" (thứ tự bất kỳ) rồi "xong"
printf 'importtime kho-a.csv kho-b.csv kho-c.csv\nquit\n' | go run ./cmd/golib   # tuần tự ~300ms, đồng thời ~100ms
printf 'fetch\nquit\n' | go run ./cmd/golib   # context timeout 100ms: kho-a kịp, kho-b "context deadline exceeded"
go test -count=10 -run TestImportAll -v ./internal/importer   # added=900 bad=2 mỗi lần
go test -race -count=10 ./internal/importer                   # -race cần cgo: Windows cài gcc (winget install BrechtSanders.WinLibs.POSIX.UCRT), đặt CGO_ENABLED=1
printf 'pipeline\nquit\n' | go run ./cmd/golib   # Tầng B: fan-out 3 stage parse -> C, Go, Rust
printf 'sources\nquit\n' | go run ./cmd/golib    # Tầng B: Group tự viết, kho-b lỗi nên huỷ kho-c (1 giờ)
go test -run "FetchTimeout|NoLeak" -v ./internal/importer   # Tầng B: testing/synctest, đồng hồ giả
```

I/O và file (Bài 10): CLI nạp `data/books.csv` khi khởi động và ghi đè file này khi `quit` (hết input mà không `quit` thì không lưu).

```sh
go test ./internal/store -run TestCSV -v   # đọc/ghi CSV, ca lỗi, round-trip
printf 'add 9786041000006,Nhà giả kim,Paulo Coelho,1988,Fiction,2\nquit\n' | go run ./cmd/golib   # thêm sách rồi lưu
printf 'report\nquit\n' | go run ./cmd/golib   # ghi data/report.txt, mỗi sách một dòng
printf 'import data/import\nquit\n' | go run ./cmd/golib   # nhập mọi .csv trong thư mục, sao lưu vào data/backup
go run ./cmd/golib init                  # Tầng B: tạo data/books.csv từ dữ liệu mẫu nhúng, đã có thì bỏ qua
go run ./cmd/golib import ../go.mod      # Tầng B: path escapes from parent
go test -run "Atomic|Outside|Init" -v ./internal/store ./cmd/golib
```

`import <tên>` chỉ đọc được bên trong `data/` (`os.Root`). Ca thư mục chỉ đọc và symlink trong test bị bỏ qua trên Windows.

HTTP API (từ Bài 12):

```sh
go run ./cmd/golib-api
curl -i localhost:8080/health
curl -i localhost:8080/books/1
```

Go workspace (Bài 2, Tầng B): `cmd/checkisbn` dùng module `github.com/vinhnx-2182/isbn` đặt cạnh thư mục `golib`, nối bằng `go.work` ở thư mục cha (không dùng `replace`):

```sh
cd ..
go work init ./golib ./isbn ./golibtools
cd golib && go run ./cmd/checkisbn   # true false
GOWORK=off go build ./...            # no required module provides package .../isbn
```

PostgreSQL 16 (từ Bài 15):

```sh
docker run -d --name golib-db -e POSTGRES_USER=golib \
  -e POSTGRES_PASSWORD=secret -e POSTGRES_DB=golib \
  -p 5432:5432 postgres:16
```
