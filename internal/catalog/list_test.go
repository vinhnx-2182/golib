package catalog

import (
	"slices"
	"testing"
)

func sampleList() List[Book] {
	return List[Book]{
		{ISBN: "1", Title: "Go", Copies: 2, Available: 2},
		{ISBN: "2", Title: "Số Đỏ", Copies: 1, Available: 0},
		{ISBN: "3", Title: "SQL", Copies: 3, Available: 1},
	}
}

func TestListMap(t *testing.T) {
	title := func(b Book) string { return b.Title }
	want := List[string]{"Go", "SQL"}
	onShelf := sampleList().Filter(func(b Book) bool { return b.Available > 0 })

	t.Run("suy luận F từ hàm", func(t *testing.T) {
		if got := onShelf.Map(title); !slices.Equal(got, want) {
			t.Errorf("Map = %v, want %v", got, want)
		}
	})
	t.Run("chỉ định F tường minh Map[string]", func(t *testing.T) {
		if got := onShelf.Map[string](title); !slices.Equal(got, want) {
			t.Errorf("Map[string] = %v, want %v", got, want)
		}
	})
	t.Run("Map ra kiểu khác và nối chuỗi", func(t *testing.T) {
		got := sampleList().Map(func(b Book) int { return b.Copies })
		if !slices.Equal(got, List[int]{2, 1, 3}) {
			t.Errorf("Map copies = %v", got)
		}
	})
}

func TestListFilter(t *testing.T) {
	if got := sampleList().Filter(func(Book) bool { return false }); len(got) != 0 {
		t.Errorf("Filter không khớp = %v, want rỗng", got)
	}
}

func TestSum(t *testing.T) {
	if got := Sum([]VND{5000, 15000, 100000}...); got != VND(120000) {
		t.Errorf("Sum VND = %d, want 120000", got)
	}
	if got := Sum(1.5, 2.5); got != 4 {
		t.Errorf("Sum float64 = %v, want 4", got)
	}
	if got := Sum[int](); got != 0 {
		t.Errorf("Sum rỗng = %d, want 0", got)
	}
}
