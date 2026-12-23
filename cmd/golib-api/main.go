// Command golib-api là HTTP JSON API của GoLib, lắng nghe ở cổng 8080.
// Catalog được nạp từ data/books.csv khi khởi động; Ctrl+C để tắt êm.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/vinhnx-2182/golib/internal/httpapi"
	"github.com/vinhnx-2182/golib/internal/store"
)

const addr = ":8080"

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
	books, err := store.LoadFile(filepath.Join("data", "books.csv"))
	if err != nil {
		return fmt.Errorf("nạp catalog: %w", err)
	}
	// MemoryStore không an toàn khi ghi đồng thời; các route hiện chỉ đọc.
	st := store.NewMemoryStore()
	for _, b := range books {
		st.Add(b)
	}
	fmt.Println("golib-api lắng nghe ở", addr)
	return httpapi.Run(ctx, httpapi.NewServer(addr, httpapi.NewMux(st)))
}
