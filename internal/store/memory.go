package store

import (
	"slices"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

// MemoryStore là Store lưu trong bộ nhớ. Method dùng pointer receiver vì phải sửa map và nextID,
// nên chỉ *MemoryStore (không phải MemoryStore) thoả Store. Không an toàn khi dùng đồng thời.
type MemoryStore struct {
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
	b.ID = s.nextID
	s.nextID++
	s.books[b.ID] = b
	return b
}

func (s *MemoryStore) Get(id int) (catalog.Book, bool) {
	b, ok := s.books[id]
	return b, ok
}

func (s *MemoryStore) Update(b catalog.Book) bool {
	if _, ok := s.books[b.ID]; !ok {
		return false
	}
	s.books[b.ID] = b
	return true
}

func (s *MemoryStore) List() []catalog.Book {
	out := make([]catalog.Book, 0, len(s.books))
	for _, b := range s.books {
		out = append(out, b)
	}
	// Map duyệt không theo thứ tự, nên phải sắp xếp để kết quả ổn định.
	slices.SortFunc(out, func(a, b catalog.Book) int { return a.ID - b.ID })
	return out
}
