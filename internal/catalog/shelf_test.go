package catalog

import (
	"slices"
	"testing"
)

func sampleBooks() []Book {
	return []Book{
		{ISBN: "9786041000001", Title: "Dế Mèn phiêu lưu ký", Copies: 2, Available: 2},
		{ISBN: "9786041000002", Title: "Số Đỏ", Copies: 1, Available: 0},
		{ISBN: "9786041000003", Title: "Tắt đèn", Copies: 3, Available: 3},
	}
}

func TestOnShelfCollect(t *testing.T) {
	var titles []string
	for _, b := range slices.Collect(OnShelf(sampleBooks())) {
		titles = append(titles, b.Title)
	}
	want := []string{"Dế Mèn phiêu lưu ký", "Tắt đèn"}
	if !slices.Equal(titles, want) {
		t.Errorf("OnShelf = %v, want %v", titles, want)
	}
}

func TestOnShelfBreak(t *testing.T) {
	runs := 0
	for range OnShelf(sampleBooks()) {
		runs++
		break
	}
	if runs != 1 {
		t.Errorf("thân vòng lặp chạy %d lần, want 1", runs)
	}
}

func TestOnShelfEmpty(t *testing.T) {
	if got := slices.Collect(OnShelf(nil)); len(got) != 0 {
		t.Errorf("OnShelf(nil) = %v, want rỗng", got)
	}
}

func TestIndexed(t *testing.T) {
	var idx []int
	var titles []string
	for i, title := range Indexed(sampleBooks()) {
		idx = append(idx, i)
		titles = append(titles, title)
	}
	if want := []int{1, 2, 3}; !slices.Equal(idx, want) {
		t.Errorf("số thứ tự = %v, want %v", idx, want)
	}
	if want := []string{"Dế Mèn phiêu lưu ký", "Số Đỏ", "Tắt đèn"}; !slices.Equal(titles, want) {
		t.Errorf("tên sách = %v, want %v", titles, want)
	}
}

func TestIndexedBreak(t *testing.T) {
	runs := 0
	for range Indexed(sampleBooks()) {
		runs++
		break
	}
	if runs != 1 {
		t.Errorf("thân vòng lặp chạy %d lần, want 1", runs)
	}
}

func TestOnShelfListKeepsInput(t *testing.T) {
	books := sampleBooks()
	backup := slices.Clone(books) // bản sao lưu độc lập để so sánh sau khi gọi

	got := OnShelfList(books)

	if want := []string{"Dế Mèn phiêu lưu ký", "Tắt đèn"}; len(got) != len(want) || got[0].Title != want[0] || got[1].Title != want[1] {
		t.Fatalf("OnShelfList = %v, want tên %v", got, want)
	}
	if !slices.Equal(books, backup) {
		t.Errorf("đầu vào bị sửa:\n got:  %v\n want: %v", books, backup)
	}
}

// Slice con books[:2] có cap còn thừa (3), nên append ghi thẳng vào mảng nền của books.
// Full slice expression books[:2:2] khoá cap = 2: append buộc phải cấp phát mảng mới.
func TestOnShelfAppendToSubslice(t *testing.T) {
	extra := Book{ISBN: "9786041000009", Title: "Sách thêm", Copies: 1, Available: 1}

	t.Run("books[:2] append ghi đè mảng nền", func(t *testing.T) {
		books := sampleBooks()
		third := books[2]
		sub := books[:2]
		_ = append(sub, extra)
		if books[2] == third {
			t.Fatal("books[2] không đổi: lỗi aliasing không xảy ra như dự đoán")
		}
		if books[2] != extra {
			t.Errorf("books[2] = %v, want %v (bị append ghi đè)", books[2], extra)
		}
	})

	t.Run("books[:2:2] append không đụng mảng nền", func(t *testing.T) {
		books := sampleBooks()
		backup := slices.Clone(books)
		sub := books[:2:2]
		if cap(sub) != 2 {
			t.Fatalf("cap(sub) = %d, want 2", cap(sub))
		}
		grown := append(sub, extra)
		if !slices.Equal(books, backup) {
			t.Errorf("mảng nền bị sửa:\n got:  %v\n want: %v", books, backup)
		}
		if len(grown) != 3 || grown[2] != extra {
			t.Errorf("grown = %v, want 3 phần tử, cuối là sách thêm", grown)
		}
	})
}
