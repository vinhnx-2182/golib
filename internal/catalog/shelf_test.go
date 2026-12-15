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
