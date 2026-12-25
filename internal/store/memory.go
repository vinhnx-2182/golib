package store

import (
	"slices"
	"sync"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

// MemoryStore là Store lưu trong bộ nhớ. Method dùng pointer receiver vì phải sửa map và nextID,
// nên chỉ *MemoryStore (không phải MemoryStore) thoả Store. Từng method an toàn khi gọi đồng thời,
// nhưng chuỗi Get rồi Update thì không nguyên tử.
type MemoryStore struct {
	mu     sync.RWMutex // bảo vệ books và nextID
	books  map[int]catalog.Book
	nextID int
}

// Kiểm tra lúc biên dịch: *MemoryStore thoả Store. Lỗi sẽ chỉ ngay file này khi thiếu method.
var _ Store = (*MemoryStore)(nil)

// NewMemoryStore tạo kho rỗng; ID đầu tiên cấp ra là 1.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{books: make(map[int]catalog.Book), nextID: 1}
}

func (s *MemoryStore) Add(b catalog.Book) catalog.Book {
	s.mu.Lock()
	defer s.mu.Unlock()
	b.ID = s.nextID
	s.nextID++
	s.books[b.ID] = b
	return b
}

func (s *MemoryStore) Get(id int) (catalog.Book, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, ok := s.books[id]
	return b, ok
}

func (s *MemoryStore) Update(b catalog.Book) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.books[b.ID]; !ok {
		return false
	}
	s.books[b.ID] = b
	return true
}

func (s *MemoryStore) Delete(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.books[id]; !ok {
		return false
	}
	delete(s.books, id)
	return true
}

// Replace thay toàn bộ sách bằng books trong một bước, cấp lại ID từ 1 theo thứ tự của books.
func (s *MemoryStore) Replace(books []catalog.Book) {
	m := make(map[int]catalog.Book, len(books))
	for i, b := range books {
		b.ID = i + 1
		m[b.ID] = b
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.books, s.nextID = m, len(books)+1
}

func (s *MemoryStore) List() []catalog.Book {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]catalog.Book, 0, len(s.books))
	for _, b := range s.books {
		out = append(out, b)
	}
	// Map duyệt không theo thứ tự, nên phải sắp xếp để kết quả ổn định.
	slices.SortFunc(out, func(a, b catalog.Book) int { return a.ID - b.ID })
	return out
}
