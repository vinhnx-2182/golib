// Package apiclient gọi HTTP JSON API của GoLib.
package apiclient

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"syscall"
	"time"
)

// httpClient dùng chung cho mọi lần gọi để tái sử dụng kết nối. Timeout tính cả thời gian đọc body;
// http.DefaultClient không có timeout nên có thể treo mãi.
var httpClient = &http.Client{Timeout: 5 * time.Second}

// wsaConnRefused là mã lỗi của Windows khi không có ai lắng nghe ở cổng đích.
const wsaConnRefused = syscall.Errno(10061)

// Book là một phần tử trong kết quả của GET /books.
type Book struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Author    string `json:"author"`
	Available int    `json:"available"`
}

// ListBooks lấy danh sách sách từ server ở baseURL, ví dụ "http://localhost:8080".
func ListBooks(baseURL string) ([]Book, error) {
	url := baseURL + "/books"
	resp, err := httpClient.Get(url)
	if errors.Is(err, wsaConnRefused) {
		// Windows diễn đạt lỗi này bằng câu khác, thêm cụm từ quen thuộc của Linux/macOS.
		return nil, fmt.Errorf("connection refused: %w", err)
	}
	if err != nil {
		return nil, err // *url.Error đã kèm method và URL
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	var books []Book
	if err := json.NewDecoder(resp.Body).Decode(&books); err != nil {
		return nil, fmt.Errorf("GET %s: đọc JSON: %w", url, err)
	}
	return books, nil
}
