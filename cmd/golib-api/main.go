// Command golib-api là HTTP JSON API của GoLib: server public ở cổng 8080, server quản trị ở 127.0.0.1:9090.
// Dữ liệu nằm trong PostgreSQL ở biến môi trường DATABASE_URL (server tự chạy migrations/ khi khởi động). POST /admin/reload thêm
// các sách còn thiếu từ data/books.csv; Ctrl+C để tắt êm.
package main

import (
	"context"
	"errors"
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

// apiKeys ánh xạ API key sang ID bạn đọc trong bảng members. Đây là key mẫu của bài tập, không dùng khi chạy thật.
var apiKeys = map[string]int{"k-alice": 1, "k-bob": 2}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("đã tắt êm")
}

func run(ctx context.Context) error {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("thiếu biến môi trường DATABASE_URL, ví dụ postgres://golib:secret@localhost:5432/golib?sslmode=disable")
	}
	db, err := store.OpenDB(ctx, dsn)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := store.Migrate(ctx, db); err != nil {
		return err
	}
	st := store.NewPGStore(db)
	// TextHandler in dạng key=value (level=INFO msg=request ...), khác định dạng mặc định của slog.
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	reload := func(ctx context.Context) (int, error) { return addMissing(ctx, st, filepath.Join("data", "books.csv")) }
	api := httpapi.New(st, logger, apiKeys)
	fmt.Println("golib-api lắng nghe ở", addr, "và", adminAddr, "(quản trị)")
	// Một server lỗi thì ctx bị huỷ và server kia cũng tắt êm.
	g, ctx := importer.WithContext(ctx)
	g.Go(func() error { return httpapi.Run(ctx, httpapi.NewServer(addr, httpapi.NewHandler(api, reload))) })
	g.Go(func() error { return httpapi.Run(ctx, httpapi.NewServer(adminAddr, httpapi.NewAdminHandler(api))) })
	return g.Wait()
}

// addMissing thêm các sách trong file CSV mà ISBN chưa có trong kho, trả số sách đã thêm.
// Sách đã có thì giữ nguyên, nên gọi lại nhiều lần không mất dữ liệu.
func addMissing(ctx context.Context, st store.Store, path string) (int, error) {
	books, err := store.LoadFile(path)
	if err != nil {
		return 0, fmt.Errorf("nạp catalog: %w", err)
	}
	n := 0
	for _, b := range books {
		_, err := st.AddBook(ctx, b)
		if errors.Is(err, catalog.ErrDuplicate) {
			continue
		}
		if err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}
