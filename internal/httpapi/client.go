package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// healthTimeout là thời hạn của một lần gọi Health.
const healthTimeout = 2 * time.Second

// NewClient tạo client có transport riêng. Clone giữ các mặc định tốt của DefaultTransport
// (proxy, HTTP/2, timeout khi kết nối) mà không sửa biến toàn cục dùng chung.
func NewClient() *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.MaxIdleConnsPerHost = 10 // mặc định 2, ít khi client chỉ gọi một server
	return &http.Client{Transport: tr, Timeout: 5 * time.Second}
}

// Health gọi url (ví dụ "http://localhost:8080/health") và trả nil khi server đáp 200.
// Quá healthTimeout, hoặc ctx hết hạn trước đó, thì lỗi thoả errors.Is(err, context.DeadlineExceeded).
func Health(ctx context.Context, client *http.Client, url string) error {
	ctx, cancel := context.WithTimeout(ctx, healthTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err // *url.Error đã kèm method và URL
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	return nil
}
