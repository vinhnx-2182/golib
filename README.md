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
