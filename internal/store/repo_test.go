package store

import (
	"testing"
	"time"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

func TestRepoBook(t *testing.T) {
	r := NewRepo[string, catalog.Book]()
	dme := catalog.Book{ISBN: "9786041000001", Title: "Dế Mèn phiêu lưu ký", Copies: 2, Available: 2}
	sodo := catalog.Book{ISBN: "9786041000002", Title: "Số Đỏ", Copies: 1, Available: 0}
	r.Put(dme.ISBN, dme)
	r.Put(sodo.ISBN, sodo)

	t.Run("Get đúng ISBN trả sách và true", func(t *testing.T) {
		got, ok := r.Get("9786041000002")
		if !ok || got != sodo {
			t.Errorf("Get = %v, %v; want %v, true", got, ok, sodo)
		}
	})

	t.Run("Get khoá không tồn tại trả Book{} và false", func(t *testing.T) {
		got, ok := r.Get("000")
		if ok {
			t.Error("ok = true, want false")
		}
		if got != (catalog.Book{}) {
			t.Errorf("got = %v, want Book{}", got)
		}
		if !(got == catalog.Book{}) {
			t.Error("got == catalog.Book{} phải là true")
		}
	})

	t.Run("Put cùng khoá ghi đè, Len không đổi", func(t *testing.T) {
		before := r.Len()
		updated := dme
		updated.Available = 1
		r.Put(dme.ISBN, updated)
		if got, _ := r.Get(dme.ISBN); got.Available != 1 {
			t.Errorf("Available = %d, want 1", got.Available)
		}
		if r.Len() != before {
			t.Errorf("Len = %d, want %d", r.Len(), before)
		}
	})

	t.Run("Delete giảm Len một và Get không còn thấy", func(t *testing.T) {
		before := r.Len()
		r.Delete(sodo.ISBN)
		if r.Len() != before-1 {
			t.Errorf("Len = %d, want %d", r.Len(), before-1)
		}
		if _, ok := r.Get(sodo.ISBN); ok {
			t.Error("Get sau Delete vẫn thấy sách")
		}
		r.Delete("000") // xoá khoá không có: không panic, Len giữ nguyên
		if r.Len() != before-1 {
			t.Errorf("Len sau Delete khoá lạ = %d, want %d", r.Len(), before-1)
		}
	})
}

func TestRepoMemberIndependent(t *testing.T) {
	books := NewRepo[string, catalog.Book]()
	members := NewRepo[int, catalog.Member]()
	books.Put("9786041000001", catalog.Book{ISBN: "9786041000001", Title: "Dế Mèn phiêu lưu ký"})
	members.Put(1, catalog.Member{ID: 1, Name: "Nguyễn Văn An", JoinedAt: time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)})
	members.Put(2, catalog.Member{ID: 2, Name: "Trần Thị Bình"})

	if books.Len() != 1 || members.Len() != 2 {
		t.Fatalf("Len sách/bạn đọc = %d/%d, want 1/2", books.Len(), members.Len())
	}
	members.Delete(1)
	if books.Len() != 1 {
		t.Errorf("xoá bạn đọc làm đổi Repo sách: Len = %d, want 1", books.Len())
	}
	if m, ok := members.Get(1); ok || m.ID != 0 {
		t.Errorf("Get(1) sau Delete = %v, %v; want zero, false", m, ok)
	}
	if m, ok := members.Get(2); !ok || m.Name != "Trần Thị Bình" {
		t.Errorf("Get(2) = %v, %v", m, ok)
	}
}
