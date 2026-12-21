// Package importer nhập sách hàng loạt từ các dòng "ISBN;Title" bằng worker pool.
package importer

import (
	"sync"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

// SafeStore là kho sách theo ISBN an toàn khi nhiều goroutine dùng chung: map của Go không an toàn
// khi ghi đồng thời (có thể panic "concurrent map writes"), nên mọi truy cập đi qua RWMutex.
type SafeStore struct {
	mu    sync.RWMutex
	books map[string]catalog.Book
}

// NewSafeStore tạo kho rỗng.
func NewSafeStore() *SafeStore {
	return &SafeStore{books: make(map[string]catalog.Book)}
}

// Add lưu sách nếu ISBN chưa có và trả true; ISBN đã có thì không ghi đè và trả false.
// Kiểm tra và ghi nằm trong cùng một lần giữ khoá ghi nên hai goroutine cùng thêm một ISBN
// thì đúng một bên thắng (tách Has rồi Put sẽ hở giữa hai bước).
func (s *SafeStore) Add(b catalog.Book) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.books[b.ISBN]; exists {
		return false
	}
	s.books[b.ISBN] = b
	return true
}

// Get trả sách theo ISBN; ok == false khi không có. Nhiều người đọc cùng lúc nhờ RLock.
func (s *SafeStore) Get(isbn string) (b catalog.Book, ok bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, ok = s.books[isbn]
	return b, ok
}

// Len trả số sách đang có.
func (s *SafeStore) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.books)
}
