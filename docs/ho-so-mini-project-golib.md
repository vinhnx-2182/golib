# Hồ sơ Mini-project GoLib

> Học phần Golang cơ bản — Bài 0: Giới thiệu học phần & Mini-project GoLib

**Thời lượng toàn học phần:** 7 ngày × 7 giờ = 49 giờ, như nhau cho cả hai nhóm. Nhóm A (học Tầng A) và Nhóm B (học Tầng A + B) học cùng lịch, chỉ khác cách phân bổ thời gian trong từng bài. 15 bài học chiếm trọn 7 ngày (một số bài bắt đầu cuối ngày này và kết thúc đầu ngày sau); tài liệu giới thiệu này nên đọc trước khi bắt đầu Ngày 1 và không tính vào thời lượng 7 ngày.

**Tài liệu này dùng để:** định hướng trước khi bắt đầu Bài 1, và làm hồ sơ mini-project tra cứu xuyên suốt 15 bài học — mọi mục "Bối cảnh đầy đủ" trong các bài đều trỏ về đây.

## 1. Giới thiệu học phần

Học phần giúp học viên nắm chắc ngôn ngữ Go từ cài đặt đến xây dựng một ứng dụng backend nhỏ hoàn chỉnh: cú pháp, kiểu dữ liệu, generics, interface, xử lý lỗi, concurrency, file, thời gian, HTTP, JSON và cơ sở dữ liệu. Thay vì học rời rạc từng chủ đề, mỗi bài thêm một lớp năng lực cùng vào một dự án — **GoLib, hệ thống quản lý thư viện sách** — để cuối học phần học viên có một sản phẩm chạy được, có test, viết đúng phong cách Go hiện đại (Go 1.27).

### 1.1. Mục tiêu học phần

Sau học phần, học viên làm được:

- Cài đặt và quản lý toolchain Go 1.27, tổ chức mã nguồn bằng module và package, dùng thành thạo `go build/run/test/vet/fmt`.
- Viết code Go đúng phong cách: kiểu dữ liệu, hàm, closure, con trỏ, slice/map/struct, generics và interface.
- Xử lý lỗi theo cách của Go (`error`, `%w`, `errors.Is/As`), phân biệt lỗi và `panic`.
- Lập trình đồng thời an toàn với goroutine, channel, `sync`, `context` và kiểm tra bằng race detector.
- Làm việc với file, CSV, thời gian, múi giờ; xây dựng HTTP JSON API bằng thư viện chuẩn `net/http` với routing và middleware.
- Truy cập PostgreSQL bằng `database/sql`, dùng transaction, và viết test cho từng tầng của ứng dụng.

### 1.2. Đối tượng và yêu cầu đầu vào

**Đối tượng:** fresher/intern hoặc lập trình viên chuyển sang Go, đã biết ít nhất một ngôn ngữ lập trình khác (Java, C#, JavaScript, Python, PHP...).

Yêu cầu đầu vào:

- Hiểu khái niệm lập trình cơ bản: biến, điều kiện, vòng lặp, hàm, mảng, đối tượng.
- Dùng được terminal (cd, ls, chạy lệnh), Git cơ bản (clone, commit, push).
- Biết HTTP và JSON ở mức nhận biết: method, status code, request/response.
- Biết câu SQL SELECT/INSERT/UPDATE đơn giản (cần từ Bài 15); Docker ở mức chạy một container có sẵn.

### 1.3. Hai nhóm học: Nhóm A (Tầng A) và Nhóm B (Tầng A + B)

Mỗi bài học chia hai tầng kiến thức và bài tập; học viên được xếp vào một trong hai nhóm:

- **Tầng A** — mục 2 (Kiến thức nền tảng) và mục 5.1 (Bài tập Tầng A). Hoàn thành Tầng A là đủ để viết được GoLib chạy đúng yêu cầu.
- **Tầng B** — mục 3 (Kiến thức nâng cao) và mục 5.2 (Bài tập Tầng B), tập trung vào tính năng mới của Go, hiệu năng, an toàn đồng thời và kiểm thử sâu hơn.

| Nhóm | Học tầng | Cách học trong mỗi bài |
|---|---|---|
| Nhóm A | Tầng A | Đọc kỹ mục 1–2, gõ lại từng đoạn code mẫu và làm đủ bài Tầng A; dành thời gian còn lại cho Học cùng AI và tự đánh giá. |
| Nhóm B | Tầng A + B | Đọc lướt Tầng A, làm nhanh bài Tầng A rồi thêm mục 3 và làm bài Tầng B. |

> **Ghi nhớ:** Hai nhóm có cùng tổng thời gian mỗi bài, ghi ở dòng "Thời lượng" đầu mỗi tài liệu học. Nên hoàn thành bài Tầng A trước rồi mới sang bài sau, vì các bài nối tiếp nhau trên cùng một mã nguồn GoLib.

### 1.4. Lộ trình 15 bài

| Bài | Chủ đề | Phần GoLib thực hành | Thời lượng |
|---|---|---|---|
| Bài 1 | Tổng quan Go & cài đặt môi trường | Cài Go 1.27, `go mod init`, CLI in `GoLib v0.1`, test đầu tiên | 2 giờ |
| Bài 2 | Package, module & import | Tách package `internal/catalog`, import, `init`, `go mod tidy` | 2 giờ |
| Bài 3 | Biến, kiểu dữ liệu & hàm | Hằng/`iota` cho Genre, hàm tính phí trễ hạn, closure sinh ID, con trỏ | 4 giờ |
| Bài 4 | Điều khiển luồng | Vòng lặp menu CLI `list\|borrow\|return\|quit`, `switch`, labeled break | 2 giờ |
| Bài 5 | Generics | `Filter`, `Map`, `Max[T cmp.Ordered]`, `Repo[K, V]`, generic method | 2 giờ |
| Bài 6 | Cấu trúc dữ liệu: array, slice, map, struct | Catalog bằng slice/map/struct: thêm, xoá, tìm, sắp xếp, nhóm theo Genre | 4 giờ |
| Bài 7 | Method & interface | Method cho Book/Loan, `Store` interface, `MemoryStore`, `Stringer` | 4 giờ |
| Bài 8 | Xử lý lỗi | `ErrNotFound`, `ErrNoCopies`, `ErrLimitReached`, `%w`, `errors.Is/As` | 4 giờ |
| Bài 9 | Concurrency (đồng thời) | Nhập sách đồng thời: goroutine, channel, worker pool, `context`, `-race` | 4 giờ |
| Bài 10 | Làm việc với I/O và file | Đọc/ghi `data/books.csv`, `bufio`, `WalkDir`, `os.Root`, `embed` | 4 giờ |
| Bài 11 | Làm việc với package time | Hạn trả 14 ngày, phí trễ hạn, múi giờ `Asia/Ho_Chi_Minh`, Ticker | 2 giờ |
| Bài 12 | net/http: server & client | `cmd/golib-api`: `GET /health`, `GET /books`, timeout, graceful shutdown | 2 giờ |
| Bài 13 | Routing & middleware | `GET /books/{id}`, `POST /books`, `POST /loans`, middleware, API key | 4 giờ |
| Bài 14 | Làm việc với JSON | Struct tag, `omitzero`, Decoder chặt, lỗi 400/415/422, json/v2 | 4 giờ |
| Bài 15 | Làm việc với database | PostgreSQL + `database/sql` (pgx), transaction mượn sách, `PGStore` | 5 giờ |

### 1.5. Lịch học 7 ngày

| Ngày | Nội dung (7 giờ/ngày) |
|---|---|
| Ngày 1 | Bài 1: Tổng quan Go & cài đặt môi trường (giờ học 1–2, 2 giờ); Bài 2: Package, module & import (giờ học 3–4, 2 giờ); Bài 3: Biến, kiểu dữ liệu & hàm (giờ học 5–7, 3 giờ — phần đầu) |
| Ngày 2 | Bài 3: Biến, kiểu dữ liệu & hàm (giờ học 1, 1 giờ — phần cuối); Bài 4: Điều khiển luồng (giờ học 2–3, 2 giờ); Bài 5: Generics (giờ học 4–5, 2 giờ); Bài 6: Cấu trúc dữ liệu: array, slice, map, struct (giờ học 6–7, 2 giờ — phần đầu) |
| Ngày 3 | Bài 6: Cấu trúc dữ liệu: array, slice, map, struct (giờ học 1–2, 2 giờ — phần cuối); Bài 7: Method & interface (giờ học 3–6, 4 giờ); Bài 8: Xử lý lỗi (giờ học 7, 1 giờ — phần đầu) |
| Ngày 4 | Bài 8: Xử lý lỗi (giờ học 1–3, 3 giờ — phần cuối); Bài 9: Concurrency (đồng thời) (giờ học 4–7, 4 giờ) |
| Ngày 5 | Bài 10: Làm việc với I/O và file (giờ học 1–4, 4 giờ); Bài 11: Làm việc với package time (giờ học 5–6, 2 giờ); Bài 12: net/http: server & client (giờ học 7, 1 giờ — phần đầu) |
| Ngày 6 | Bài 12: net/http: server & client (giờ học 1, 1 giờ — phần cuối); Bài 13: Routing & middleware (giờ học 2–5, 4 giờ); Bài 14: Làm việc với JSON (giờ học 6–7, 2 giờ — phần đầu) |
| Ngày 7 | Bài 14: Làm việc với JSON (giờ học 1–2, 2 giờ — phần cuối); Bài 15: Làm việc với database (giờ học 3–7, 5 giờ) |
| **Tổng** | **15 bài = 7 ngày × 7 giờ = 49 giờ** |

### 1.6. Cấu trúc một tài liệu bài học và cách học

Mọi tài liệu bài học dùng chung cấu trúc 7 mục, giúp học viên biết trước mình cần làm gì ở từng phần:

1. **Mục tiêu** — năng lực đo được sau bài, chia Tầng A/Tầng B.
2. **Kiến thức nền tảng (Tầng A)** và 3. **Kiến thức nâng cao (Tầng B)** — lý thuyết kèm code mẫu chạy được trên Go 1.27, lỗi thường gặp và tài liệu tham khảo cuối mỗi tiểu mục.
4. **Kiểm tra kiến thức nhanh** — 5 câu trắc nghiệm tình huống, làm trước khi thực hành.
5. **Bài tập** trên mini-project GoLib, mỗi bài có "Yêu cầu kiểm chứng" quan sát được (output lệnh, `go test`, `curl`).
6. **Gợi ý Học cùng AI** — prompt mẫu để hiểu sâu và tự review, không để AI làm thay.
7. **Tự đánh giá** — bảng tiêu chí đánh dấu khi đạt và câu hỏi thảo luận.

Cách học hiệu quả:

- Đọc mục 1 và 4 trước để biết đích đến; làm quiz, câu nào chưa chắc thì đọc lại tiểu mục tương ứng.
- Bám tổng thời lượng ghi ở đầu mỗi bài; hết giờ thì ghi lại phần còn dở để bù vào buổi sau.
- Tự gõ code mẫu thay vì copy; chạy `go vet ./...` và `go test ./...` sau mỗi thay đổi, đọc kỹ thông báo lỗi của trình biên dịch.
- Commit Git sau mỗi bài tập với thông điệp rõ ràng (ví dụ `bai6: catalog dùng map theo ISBN`) để dễ quay lại.
- Chỉ đánh dấu tiêu chí ở mục 7 sau khi đã thực hiện đúng cách tự kiểm.

### 1.7. Tiêu chí hoàn thành học phần

| Nhóm | Điều kiện hoàn thành |
|---|---|
| Nhóm A (Tầng A) | Đạt toàn bộ tiêu chí Tầng A ở mục 7 của 15 bài; GoLib CLI chạy đủ lệnh `list`, `borrow`, `return`, `quit`; HTTP API đủ các endpoint ở mục 2.6 trả đúng mã trạng thái; `go vet ./...` sạch và `go test ./...` pass. |
| Nhóm B (Tầng A + B) | Đạt điều kiện của Nhóm A và toàn bộ tiêu chí Tầng B; `go test -race ./...` sạch; có test cho tầng store với PostgreSQL thật; dùng được ít nhất một tính năng Go 1.25–1.27 (`sync.WaitGroup.Go`, `errors.AsType`, generic method, `encoding/json/v2`) đúng chỗ. |

## 2. Mini-project GoLib

Toàn bộ bài tập của học phần thực hiện trên một mini-project duy nhất. Phần này mô tả bối cảnh, phạm vi, mô hình dữ liệu, quy tắc nghiệp vụ và giao diện (CLI, HTTP API) mà học viên cần nắm trước khi viết dòng code đầu tiên.

### 2.1. GoLib là gì và vì sao chọn

**GoLib** là hệ thống quản lý thư viện sách nhỏ: quản lý đầu sách, bạn đọc và phiếu mượn/trả. Dự án bắt đầu là một chương trình dòng lệnh (CLI), dần trở thành một HTTP JSON API lưu dữ liệu trong PostgreSQL.

Lý do chọn GoLib: nghiệp vụ quen thuộc nên học viên tập trung vào Go thay vì vào miền bài toán; đủ phong phú để dùng mọi chủ đề của học phần — hằng số và phép tính phí (Bài 3), tập hợp dữ liệu (Bài 6), interface lưu trữ (Bài 7), lỗi nghiệp vụ (Bài 8), nhập dữ liệu đồng thời (Bài 9), file CSV (Bài 10), hạn trả theo ngày (Bài 11), API và database (Bài 12–15); và mỗi bước đều kiểm chứng được bằng test hoặc lệnh cụ thể.

### 2.2. Tính năng của GoLib

- **Quản lý đầu sách:** thêm, xem, tìm theo ISBN/tác giả/thể loại, sắp xếp theo năm, thống kê theo thể loại.
- **Mượn và trả sách:** kiểm tra số bản còn trên kệ, giới hạn số sách mỗi bạn đọc đang mượn, tính hạn trả và phí trễ hạn.
- **Nhập/xuất dữ liệu:** đọc danh mục từ file CSV, nhập đồng thời nhiều nguồn, lưu lại khi thoát.
- **Giao diện dòng lệnh:** menu `list`, `borrow <isbn>`, `return <isbn>`, `quit`.
- **HTTP JSON API:** xem/tạo/xoá sách, tạo phiếu mượn, kiểm tra sức khoẻ dịch vụ; có middleware log, recover và xác thực bằng API key.
- **Lưu trữ bền vững:** PostgreSQL qua `database/sql`, nghiệp vụ mượn sách chạy trong một transaction.

### 2.3. Vai trò của học viên và phạm vi

> **Bối cảnh và vai trò:** Học viên đóng vai lập trình viên Go duy nhất của một thư viện nhỏ đang quản lý sách bằng file Excel. Thủ thư cần một công cụ dòng lệnh để tra cứu và ghi nhận mượn/trả ngay, sau đó là một API để đội làm web/mobile xây dựng giao diện.
>
> Phạm vi: chỉ phần backend và CLI (Go + PostgreSQL). Không làm giao diện web. Mỗi bài là một mốc giao hàng nhỏ, có kiểm chứng rõ ràng; code phải qua `go vet` và `go test`.

Mỗi bài học tương ứng một mốc: Bài 1–2 dựng dự án, Bài 3–8 xây nghiệp vụ cốt lõi trong bộ nhớ, Bài 9–11 thêm nhập dữ liệu đồng thời, file và thời gian, Bài 12–14 mở HTTP JSON API, Bài 15 chuyển sang PostgreSQL.

### 2.4. Mô hình dữ liệu

| Thực thể | Trường chính | Ghi chú |
|---|---|---|
| Book | ID, ISBN (13 chữ số, duy nhất), Title, Author, Year, Genre, Copies (tổng số bản), Available (số bản còn trên kệ) | `Genre` là kiểu số dùng `iota`: Fiction, Science, History, Tech |
| Member | ID, Name, Email, JoinedAt | Bạn đọc của thư viện |
| Loan | ID, BookID, MemberID, BorrowedAt, DueAt, ReturnedAt (`*time.Time`, nil = chưa trả) | Phiếu mượn; một Book có nhiều Loan theo thời gian |

```go
type Book struct {
	ID        int
	ISBN      string // 13 chữ số, duy nhất
	Title     string
	Author    string
	Year      int
	Genre     Genre // iota: Fiction, Science, History, Tech
	Copies    int   // tổng số bản
	Available int   // số bản còn trên kệ
}

type Loan struct {
	ID, BookID, MemberID int
	BorrowedAt, DueAt    time.Time
	ReturnedAt           *time.Time // nil = chưa trả
}
```

### 2.5. Quy tắc nghiệp vụ

| Quy tắc | Giá trị | Dùng từ bài |
|---|---|---|
| Số sách tối đa một bạn đọc mượn cùng lúc | 3 cuốn | Bài 3 (hằng số), Bài 8 (`ErrLimitReached`), Bài 15 (transaction) |
| Hạn trả | 14 ngày kể từ ngày mượn | Bài 3, Bài 11 (`time`) |
| Phí trễ hạn | 5.000 đ/ngày, tối đa 100.000 đ | Bài 3, Bài 11 |
| Không cho mượn khi hết bản | `Available == 0` → lỗi `ErrNoCopies` | Bài 3, Bài 8, Bài 15 |
| Không tìm thấy sách/bạn đọc | Lỗi `ErrNotFound`; HTTP trả 404 | Bài 8, Bài 13 |

> **Lưu ý:** Các con số trên dùng thống nhất trong mọi bài và mọi "Yêu cầu kiểm chứng". Khi tự viết test, hãy dùng đúng các giá trị này để so sánh kết quả với tài liệu.

### 2.6. Giao diện của GoLib: CLI và HTTP API

Giao diện dòng lệnh (Bài 4–11):

| Lệnh | Tác dụng |
|---|---|
| `list` | liệt kê sách (ISBN, tiêu đề, số bản còn/tổng) |
| `borrow <isbn>` | mượn một cuốn; báo lỗi khi hết bản hoặc vượt giới hạn |
| `return <isbn>` | trả sách, in phí trễ hạn nếu có |
| `quit` | lưu dữ liệu (từ Bài 10) và thoát |

HTTP JSON API (Bài 12–15):

| Method | Đường dẫn | Mô tả | Bài |
|---|---|---|---|
| `GET` | `/health` | kiểm tra dịch vụ còn sống | 12 |
| `GET` | `/books` | danh sách sách | 12, 13 |
| `GET` | `/books/{id}` | chi tiết một cuốn; 404 nếu không có | 13 |
| `POST` | `/books` | tạo sách mới (JSON); 201 | 13, 14 |
| `DELETE` | `/books/{id}` | xoá sách | 13 |
| `POST` | `/loans` | tạo phiếu mượn; 201 hoặc lỗi nghiệp vụ | 13, 15 |

API dùng JSON cho request và response; route khai báo bằng pattern của `http.ServeMux` (có method và wildcard từ Go 1.22, ví dụ `GET /books/{id}`); các route ghi dữ liệu yêu cầu header `X-API-Key`.

### 2.7. Môi trường và công cụ

| Thành phần | Phiên bản / công cụ | Ghi chú |
|---|---|---|
| Ngôn ngữ | Go 1.27 (bản mới nhất, ví dụ go1.27.1) | Chỉ Go 1.27 và 1.26 còn được hỗ trợ; tài liệu viết theo 1.27 |
| Editor | VS Code + extension Go (gopls) hoặc GoLand | Bật format khi lưu (gofmt) |
| Thư viện | Chủ yếu thư viện chuẩn | Bài 15 dùng driver `github.com/jackc/pgx/v5` |
| Cơ sở dữ liệu | PostgreSQL 16 (Docker) | Chỉ cần từ Bài 15 |
| Kiểm thử | `go test`, `httptest`, race detector (`-race`) | Race detector cần trình biên dịch C (cgo) |
| Công cụ khác | Git, curl hoặc Postman, Docker | Cài trước khi học |

```sh
go version                 # go version go1.27.x ...
go mod init github.com/<user>/golib
# Bài 15: PostgreSQL 16 bằng Docker
docker run -d --name golib-db -e POSTGRES_USER=golib \
  -e POSTGRES_PASSWORD=secret -e POSTGRES_DB=golib \
  -p 5432:5432 postgres:16
```

### 2.8. Cấu trúc dự án đích

Cấu trúc dự án mà học viên sẽ có sau Bài 15 (dựng dần từ Bài 1):

```
golib/
├── cmd/golib/main.go        # CLI (Bài 1–11)
├── cmd/golib-api/main.go    # HTTP API (Bài 12–15)
├── internal/catalog/        # Book, Genre, nghiệp vụ mượn/trả
├── internal/store/          # Store, MemoryStore, PGStore
├── internal/httpapi/        # handler, router, middleware
├── data/books.csv           # dữ liệu mẫu
├── go.mod
└── go.sum
```

### 2.9. Kiểm thử nghiệm thu

Nghiệm thu cuối học phần dựa trên ba nhóm kiểm tra, học viên tự chạy được trên máy:

- **Chất lượng mã:** `gofmt -l .` không in file nào, `go vet ./...` không báo lỗi.
- **Kiểm thử:** `go test ./...` pass; Nhóm B thêm `go test -race ./...` sạch và test tầng store chạy với PostgreSQL thật.
- **Hành vi:** chạy `go run ./cmd/golib-api` rồi gọi các endpoint ở mục 2.6 bằng curl — đúng mã trạng thái (200, 201, 400, 404, 405, 415...) và đúng nội dung JSON như các bài 12–15 mô tả.

```sh
gofmt -l .
go vet ./...
go test -race ./...
curl -i localhost:8080/health
curl -i localhost:8080/books/1
```

> **Ghi nhớ:** Khi một kiểm thử fail, sửa code cho đúng yêu cầu — không sửa test hay yêu cầu kiểm chứng để "cho qua". Ghi lại lệnh và kết quả vào README của dự án để người review chạy lại được.

## 3. Tài liệu tham khảo chung

Các nguồn chính dùng xuyên suốt học phần; tài liệu chuyên sâu cho từng chủ đề nằm ở mục "Tài liệu tham khảo" cuối mỗi tiểu mục trong các bài học.

- [A Tour of Go](https://go.dev/tour/)
- [The Go Programming Language Specification](https://go.dev/ref/spec)
- [Go Documentation](https://go.dev/doc/)
- [Go 1.27 Release Notes](https://go.dev/doc/go1.27)
- [How to Write Go Code](https://go.dev/doc/code)
- [Standard library – pkg.go.dev](https://pkg.go.dev/std)
- [Go by Example](https://gobyexample.com/)
