package store

import (
	"sync"
	"testing"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

func TestReplace(t *testing.T) {
	st := NewMemoryStore()
	st.Add(catalog.Book{Title: "cũ"})
	st.Replace([]catalog.Book{{ID: 7, Title: "A"}, {ID: 9, Title: "B"}})

	got := st.List()
	if len(got) != 2 || got[0].ID != 1 || got[0].Title != "A" || got[1].ID != 2 || got[1].Title != "B" {
		t.Errorf("List sau Replace = %v, muốn A và B với ID 1, 2", got)
	}
	if b := st.Add(catalog.Book{Title: "C"}); b.ID != 3 {
		t.Errorf("Add sau Replace cấp ID %d, muốn 3", b.ID)
	}
}

// Người đọc phải thấy trọn danh sách cũ hoặc mới, không thấy kho đang nạp dở. Chạy với -race.
func TestReplaceConcurrent(t *testing.T) {
	books := make([]catalog.Book, 5)
	st := NewMemoryStore()
	st.Replace(books)
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 200 {
				st.Replace(books)
			}
		})
		wg.Go(func() {
			for range 200 {
				if n := len(st.List()); n != 5 {
					t.Errorf("List có %d sách, muốn 5", n)
				}
			}
		})
	}
	wg.Wait()
}
