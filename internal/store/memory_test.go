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

func TestDelete(t *testing.T) {
	st := NewMemoryStore()
	st.Add(catalog.Book{Title: "A"})
	st.Add(catalog.Book{Title: "B"})
	for _, c := range []struct {
		name string
		id   int
		want bool
	}{{"có sách", 2, true}, {"đã xoá", 2, false}, {"không có sách", 99, false}} {
		t.Run(c.name, func(t *testing.T) {
			if got := st.Delete(c.id); got != c.want {
				t.Errorf("Delete(%d) = %v, muốn %v", c.id, got, c.want)
			}
		})
	}
	if got := st.List(); len(got) != 1 || got[0].Title != "A" {
		t.Errorf("List = %v, muốn chỉ còn A", got)
	}
	if b := st.Add(catalog.Book{Title: "C"}); b.ID != 3 {
		t.Errorf("Add sau Delete cấp ID %d, muốn 3", b.ID)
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
