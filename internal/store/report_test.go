package store

import (
	"testing"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

// fakeReader là BookReader giả: chỉ giữ một slice cố định, không cần MemoryStore.
type fakeReader struct {
	books []catalog.Book
}

func (f fakeReader) Get(id int) (catalog.Book, bool) {
	for _, b := range f.books {
		if b.ID == id {
			return b, true
		}
	}
	return catalog.Book{}, false
}

func (f fakeReader) List() []catalog.Book { return f.books }

func TestReport(t *testing.T) {
	tests := []struct {
		name string
		r    BookReader
		want string
	}{
		{"kho rỗng", fakeReader{}, "0 đầu sách, 0 còn trên kệ"},
		{
			"một cuốn hết, hai cuốn còn",
			fakeReader{books: []catalog.Book{
				{ID: 1, Copies: 2, Available: 2},
				{ID: 2, Copies: 1, Available: 0},
				{ID: 3, Copies: 3, Available: 1},
			}},
			"3 đầu sách, 2 còn trên kệ",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Report(tt.r); got != tt.want {
				t.Errorf("Report = %q, want %q", got, tt.want)
			}
		})
	}
}
