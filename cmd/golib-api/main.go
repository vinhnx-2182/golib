// Command golib-api là HTTP JSON API của GoLib: server public ở cổng 8080, server quản trị ở 127.0.0.1:9090.
// Khởi động với 3 sách mẫu, POST /admin/reload thay bằng data/books.csv; Ctrl+C để tắt êm.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/vinhnx-2182/golib/internal/catalog"
	"github.com/vinhnx-2182/golib/internal/httpapi"
	"github.com/vinhnx-2182/golib/internal/importer"
	"github.com/vinhnx-2182/golib/internal/store"
)

const (
	addr      = ":8080"
	adminAddr = "127.0.0.1:9090" // chỉ máy này gọi được
)

// apiKeys ánh xạ API key sang ID bạn đọc. Đây là key mẫu của bài tập, không dùng khi chạy thật.
var apiKeys = map[string]int{"k-alice": 1, "k-bob": 2}

// seedBooks là các sách có sẵn khi khởi động, nhận ID 1–3.
var seedBooks = []catalog.Book{
	{ISBN: "9786041000001", Title: "Dế Mèn phiêu lưu ký", Author: "Tô Hoài", Year: 1941, Genre: catalog.Fiction, Copies: 2, Available: 2},
	{ISBN: "9786041000002", Title: "Số Đỏ", Author: "Vũ Trọng Phụng", Year: 1936, Genre: catalog.Fiction, Copies: 1, Available: 0},
	{ISBN: "9786041000003", Title: "Vũ trụ", Author: "Stephen Hawking", Year: 2001, Genre: catalog.Science, Copies: 3, Available: 3},
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "lỗi:", err)
		os.Exit(1)
	}
	fmt.Println("đã tắt êm")
}

func run(ctx context.Context) error {
	// TextHandler in dạng key=value (level=INFO msg=request ...), khác định dạng mặc định của slog.
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	st := store.NewMemoryStore()
	st.Replace(seedBooks)
	// File lỗi thì giữ nguyên catalog đang có.
	reload := func() (int, error) {
		books, err := store.LoadFile(filepath.Join("data", "books.csv"))
		if err != nil {
			return 0, fmt.Errorf("nạp catalog: %w", err)
		}
		st.Replace(books)
		return len(books), nil
	}
	api := httpapi.New(st, logger, apiKeys)
	fmt.Println("golib-api lắng nghe ở", addr, "và", adminAddr, "(quản trị)")
	// Một server lỗi thì ctx bị huỷ và server kia cũng tắt êm.
	g, ctx := importer.WithContext(ctx)
	g.Go(func() error { return httpapi.Run(ctx, httpapi.NewServer(addr, httpapi.NewHandler(api, reload))) })
	g.Go(func() error { return httpapi.Run(ctx, httpapi.NewServer(adminAddr, httpapi.NewAdminHandler(api))) })
	return g.Wait()
}
