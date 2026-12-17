package main

import (
	"slices"
	"testing"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

func sampleShelf() Shelf {
	return Shelf{
		{ID: 1, Title: "Go", Year: 2015, Genre: catalog.Tech, Copies: 1, Available: 1},
		{ID: 2, Title: "Số Đỏ", Year: 1936, Genre: catalog.Fiction, Copies: 1, Available: 1},
		{ID: 3, Title: "Rust", Year: 2018, Genre: catalog.Tech, Copies: 2, Available: 1},
		{ID: 4, Title: "SQL", Year: 2012, Genre: catalog.Tech, Copies: 1, Available: 0},
	}
}

func techOnShelf(b catalog.Book) bool { return b.Genre == catalog.Tech && b.IsAvailable() }

func TestShelfFilterMap(t *testing.T) {
	tech := sampleShelf().Filter(techOnShelf)

	t.Run("Map ra []string (suy luận T)", func(t *testing.T) {
		got := tech.Map(func(b catalog.Book) string { return b.Title })
		if want := []string{"Go", "Rust"}; !slices.Equal(got, want) {
			t.Errorf("titles = %v, want %v", got, want)
		}
	})

	t.Run("Map ra []int (T tường minh)", func(t *testing.T) {
		got := tech.Map[int](func(b catalog.Book) int { return b.Year })
		if want := []int{2015, 2018}; !slices.Equal(got, want) {
			t.Errorf("years = %v, want %v", got, want)
		}
	})

	t.Run("kệ rỗng cho slice rỗng", func(t *testing.T) {
		if got := Shelf(nil).Map(func(b catalog.Book) int { return b.Year }); len(got) != 0 {
			t.Errorf("got %v, want rỗng", got)
		}
	})
}
