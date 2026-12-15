package catalog

import (
	"slices"
	"testing"
)

func TestFilter(t *testing.T) {
	books := []Book{
		{ISBN: "1", Title: "A", Copies: 2, Available: 2},
		{ISBN: "2", Title: "B", Copies: 1, Available: 0},
		{ISBN: "3", Title: "C", Copies: 3, Available: 1},
	}
	got := Filter(books, func(b Book) bool { return b.Available > 0 })
	if len(got) != 2 || got[0].Title != "A" || got[1].Title != "C" {
		t.Errorf("Filter còn trên kệ = %v, want [A C]", got)
	}
	if got := Filter([]int{1, 2, 3}, func(int) bool { return false }); len(got) != 0 {
		t.Errorf("Filter không khớp = %v, want rỗng", got)
	}
}

func TestMap(t *testing.T) {
	books := []Book{{Title: "A", Year: 2019}, {Title: "B", Year: 2023}}
	if got, want := Map(books, func(b Book) string { return b.Title }), []string{"A", "B"}; !slices.Equal(got, want) {
		t.Errorf("Map tên = %v, want %v", got, want)
	}
	if got, want := Map(books, func(b Book) int { return b.Year }), []int{2019, 2023}; !slices.Equal(got, want) {
		t.Errorf("Map năm = %v, want %v", got, want)
	}
	if got := Map([]int(nil), func(i int) int { return i }); len(got) != 0 {
		t.Errorf("Map slice rỗng = %v, want rỗng", got)
	}
}

func TestMaxOf(t *testing.T) {
	if got, ok := MaxOf([]int{2019, 2023, 2021}); got != 2023 || !ok {
		t.Errorf("MaxOf int = %d, %v; want 2023, true", got, ok)
	}
	if got, ok := MaxOf([]string{"SQL", "Go", "AI"}); got != "SQL" || !ok {
		t.Errorf("MaxOf string = %q, %v; want \"SQL\", true", got, ok)
	}
	if got, ok := MaxOf([]int{}); got != 0 || ok {
		t.Errorf("MaxOf rỗng = %d, %v; want 0, false", got, ok)
	}
	if got, ok := MaxOf([]float64{-3.5}); got != -3.5 || !ok {
		t.Errorf("MaxOf một phần tử âm = %v, %v; want -3.5, true", got, ok)
	}
}
