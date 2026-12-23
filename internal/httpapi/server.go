package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// shutdownTimeout là thời gian tối đa chờ các request đang chạy khi tắt server.
const shutdownTimeout = 10 * time.Second

// NewServer tạo server có đủ timeout; http.Server mặc định không giới hạn nên client chậm giữ được kết nối mãi.
func NewServer(addr string, h http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second, // phải dài hơn handler chậm nhất (/debug/slow: 3 giây)
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
}

// Run chạy srv tới khi ctx bị huỷ rồi tắt êm: ngừng nhận kết nối mới, chờ request đang chạy xong.
// Trả nil khi tắt êm, trả lỗi khi không mở được cổng hoặc chờ quá shutdownTimeout.
func Run(ctx context.Context, srv *http.Server) error {
	errc := make(chan error, 1) // có đệm để goroutine không kẹt khi Run đã trả về
	go func() { errc <- srv.ListenAndServe() }()

	select {
	case err := <-errc:
		return fmt.Errorf("chạy server: %w", err)
	case <-ctx.Done():
	}

	// ctx đã huỷ nên phải dùng context mới, nếu không Shutdown trả về ngay.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("tắt server: %w", err)
	}
	return nil
}
