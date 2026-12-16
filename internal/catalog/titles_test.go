package catalog

import (
	"fmt"
	"slices"
	"testing"
)

// thousandBooks tạo n sách có ISBN và tên khác nhau.
func thousandBooks(n int) []Book {
	books := make([]Book, n)
	for i := range books {
		books[i] = Book{
			ID:        i + 1,
			ISBN:      fmt.Sprintf("%013d", i+1),
			Title:     fmt.Sprintf("Sách số %d", i+1),
			Copies:    1,
			Available: 1,
		}
	}
	return books
}

var benchBooks = thousandBooks(1000)

func TestTitles(t *testing.T) {
	books := thousandBooks(1000)
	grow, prealloc := TitlesGrow(books), TitlesPrealloc(books)
	if len(grow) != 1000 || !slices.Equal(grow, prealloc) {
		t.Fatalf("TitlesGrow và TitlesPrealloc phải cho cùng kết quả 1000 tên (len %d và %d)", len(grow), len(prealloc))
	}
	if grow[0] != "Sách số 1" || grow[999] != "Sách số 1000" {
		t.Errorf("thứ tự sai: đầu %q, cuối %q", grow[0], grow[999])
	}
	if got := TitlesGrow(nil); len(got) != 0 {
		t.Errorf("TitlesGrow(nil) = %v, want rỗng", got)
	}
}

func TestIndexByISBN(t *testing.T) {
	books := thousandBooks(1000)
	idx := IndexByISBN(books)
	if len(idx) != 1000 {
		t.Fatalf("len = %d, want 1000", len(idx))
	}
	if i, ok := idx[books[250].ISBN]; !ok || i != 250 {
		t.Errorf("idx[ISBN thứ 251] = %d, %v; want 250, true", i, ok)
	}
}

// Đo trên 1000 sách (go test -bench . -benchmem, Apple M2):
//
//	BenchmarkTitlesGrow      3863 ns/op   35184 B/op   11 allocs/op
//	BenchmarkTitlesPrealloc  1900 ns/op   16384 B/op    1 allocs/op
//
// Vì sao khác nhau: TitlesGrow để append tự mở rộng slice từ nil. Mỗi lần hết cap, append cấp phát
// mảng mới lớn gấp đôi rồi chép phần tử cũ sang, nên 1000 phần tử cần cỡ 11 lần cấp phát và
// các mảng trung gian bị bỏ đi (B/op gấp hơn 2 lần). TitlesPrealloc biết trước len(books) nên
// cấp phát đúng một mảng 1000 x 16 byte = 16384 B, append không bao giờ phải mở rộng.
func BenchmarkTitlesGrow(b *testing.B) {
	for b.Loop() {
		TitlesGrow(benchBooks)
	}
}

func BenchmarkTitlesPrealloc(b *testing.B) {
	for b.Loop() {
		TitlesPrealloc(benchBooks)
	}
}
