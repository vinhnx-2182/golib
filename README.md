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

HTTP API (từ Bài 12):

```sh
go run ./cmd/golib-api
curl -i localhost:8080/health
curl -i localhost:8080/books/1
```

PostgreSQL 16 (từ Bài 15):

```sh
docker run -d --name golib-db -e POSTGRES_USER=golib \
  -e POSTGRES_PASSWORD=secret -e POSTGRES_DB=golib \
  -p 5432:5432 postgres:16
```
