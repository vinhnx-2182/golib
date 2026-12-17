package store

import (
	"slices"
	"testing"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

func TestMemoryStoreAdd(t *testing.T) {
	s := NewMemoryStore()
	var ids []int
	for _, title := range []string{"Go", "SQL", "AI"} {
		ids = append(ids, s.Add(catalog.Book{Title: title}).ID)
	}
	if want := []int{1, 2, 3}; !slices.Equal(ids, want) {
		t.Errorf("ID cấp ra = %v, want %v", ids, want)
	}
}

func TestMemoryStoreGet(t *testing.T) {
	s := NewMemoryStore()
	added := s.Add(catalog.Book{Title: "Go", Copies: 2, Available: 2})

	tests := []struct {
		name   string
		id     int
		want   catalog.Book
		wantOK bool
	}{
		{"ID có tồn tại", added.ID, added, true},
		{"ID không tồn tại", 99, catalog.Book{}, false},
		{"ID 0", 0, catalog.Book{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := s.Get(tt.id)
			if ok != tt.wantOK || got != tt.want {
				t.Errorf("Get(%d) = %v, %v; want %v, %v", tt.id, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestMemoryStoreUpdate(t *testing.T) {
	s := NewMemoryStore()
	b := s.Add(catalog.Book{Title: "Go", Copies: 2, Available: 2})

	t.Run("ID lạ trả false và không thêm sách", func(t *testing.T) {
		if s.Update(catalog.Book{ID: 42, Title: "Ma"}) {
			t.Error("Update ID lạ = true, want false")
		}
		if n := len(s.List()); n != 1 {
			t.Errorf("len(List) = %d, want 1", n)
		}
	})

	t.Run("ID có thật ghi đè", func(t *testing.T) {
		b.Available = 1
		if !s.Update(b) {
			t.Fatal("Update = false, want true")
		}
		if got, _ := s.Get(b.ID); got.Available != 1 {
			t.Errorf("Available sau Update = %d, want 1", got.Available)
		}
	})
}

func TestMemoryStoreListSorted(t *testing.T) {
	s := NewMemoryStore()
	// Thêm nhiều sách để duyệt map khó tình cờ ra đúng thứ tự.
	for i := range 20 {
		s.Add(catalog.Book{Title: string(rune('A' + i))})
	}
	ids := catalog.Map(s.List(), func(b catalog.Book) int { return b.ID })
	if !slices.IsSorted(ids) || len(ids) != 20 {
		t.Errorf("List theo ID = %v, want 20 phần tử tăng dần", ids)
	}
}

func TestCountAvailable(t *testing.T) {
	s := NewMemoryStore()
	if got := CountAvailable(s); got != 0 {
		t.Errorf("kho rỗng: CountAvailable = %d, want 0", got)
	}
	s.Add(catalog.Book{Title: "Go", Copies: 2, Available: 2})
	s.Add(catalog.Book{Title: "Số Đỏ", Copies: 1, Available: 0})
	s.Add(catalog.Book{Title: "Tắt đèn", Copies: 3, Available: 1})
	if got := CountAvailable(s); got != 2 {
		t.Errorf("CountAvailable = %d, want 2", got)
	}
}
