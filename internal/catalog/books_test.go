package catalog

import (
	"errors"
	"slices"
	"testing"
)

// fiveBooks là 5 sách mẫu của Bài 6, theo thứ tự thêm vào.
func fiveBooks() []Book {
	return []Book{
		{ID: 1, ISBN: "9786041000001", Title: "Dế Mèn phiêu lưu ký", Author: "Tô Hoài", Year: 1941, Genre: Fiction, Copies: 2, Available: 2},
		{ID: 2, ISBN: "9786041000002", Title: "Số Đỏ", Author: "Vũ Trọng Phụng", Year: 1936, Genre: Fiction, Copies: 1, Available: 0},
		{ID: 3, ISBN: "9786041000003", Title: "Vũ trụ", Author: "Stephen Hawking", Year: 2001, Genre: Science, Copies: 3, Available: 3},
		{ID: 4, ISBN: "9786041000004", Title: "Việt sử ký", Author: "Ngô Sĩ Liên", Year: 1479, Genre: History, Copies: 1, Available: 1},
		{ID: 5, ISBN: "9786041000005", Title: "Go", Author: "Alan Donovan", Year: 2015, Genre: Tech, Copies: 2, Available: 2},
	}
}

func newFiveBookCatalog(t *testing.T) *Catalog {
	t.Helper()
	c := NewCatalog()
	for _, b := range fiveBooks() {
		if err := c.Add(b); err != nil {
			t.Fatalf("Add(%q) = %v", b.ISBN, err)
		}
	}
	return c
}

func TestCatalogAddDuplicate(t *testing.T) {
	c := newFiveBookCatalog(t)
	dup := Book{ISBN: "9786041000003", Title: "Bản trùng"}
	err := c.Add(dup)
	if !errors.Is(err, ErrDuplicate) {
		t.Fatalf("Add trùng ISBN = %v, want ErrDuplicate", err)
	}
	if c.Len() != 5 {
		t.Errorf("Len = %d, want 5 (sách trùng không được thêm)", c.Len())
	}
	if got, _ := c.Find(dup.ISBN); got.Title != "Vũ trụ" {
		t.Errorf("Find sau Add trùng = %q, want sách gốc \"Vũ trụ\"", got.Title)
	}
}

// Các bước chạy tuần tự trên cùng một Catalog: xoá làm dịch vị trí nên Find phải còn đúng sau mỗi bước.
func TestCatalogRemoveFind(t *testing.T) {
	c := newFiveBookCatalog(t)
	steps := []struct {
		name        string
		remove      string
		wantRemoved bool
		wantLen     int
		find        string
		wantTitle   string // rỗng = không tìm thấy
	}{
		{"xoá sách thứ 2", "9786041000002", true, 4, "9786041000002", ""},
		{"xoá ISBN không tồn tại", "000", false, 4, "000", ""},
		{"sách thứ 5 vẫn đúng sau khi xoá", "", false, 4, "9786041000005", "Go"},
		{"sách thứ 3 dịch vị trí vẫn đúng", "", false, 4, "9786041000003", "Vũ trụ"},
		{"xoá sách đầu", "9786041000001", true, 3, "9786041000001", ""},
		{"sách thứ 5 sau lần xoá thứ hai", "", false, 3, "9786041000005", "Go"},
	}
	for _, s := range steps {
		t.Run(s.name, func(t *testing.T) {
			if s.remove != "" {
				if got := c.Remove(s.remove); got != s.wantRemoved {
					t.Errorf("Remove(%q) = %v, want %v", s.remove, got, s.wantRemoved)
				}
			}
			if c.Len() != s.wantLen {
				t.Errorf("Len = %d, want %d", c.Len(), s.wantLen)
			}
			got, ok := c.Find(s.find)
			if ok != (s.wantTitle != "") || got.Title != s.wantTitle {
				t.Errorf("Find(%q) = %q, %v; want %q", s.find, got.Title, ok, s.wantTitle)
			}
		})
	}
}

func TestCatalogGroupByGenre(t *testing.T) {
	c := newFiveBookCatalog(t)
	counts := c.CountByGenre()
	for g, want := range map[Genre]int{Fiction: 2, Science: 1, History: 1, Tech: 1} {
		if counts[g] != want {
			t.Errorf("CountByGenre()[%s] = %d, want %d", genreName(g), counts[g], want)
		}
	}
	fiction := c.GroupByGenre()[Fiction]
	if len(fiction) != 2 || fiction[0].Title != "Dế Mèn phiêu lưu ký" || fiction[1].Title != "Số Đỏ" {
		t.Errorf("GroupByGenre()[Fiction] = %v, want [Dế Mèn phiêu lưu ký, Số Đỏ]", fiction)
	}
	if got := NewCatalog().CountByGenre(); len(got) != 0 {
		t.Errorf("CountByGenre catalog rỗng = %v, want rỗng", got)
	}
}

func TestGenreName(t *testing.T) {
	cases := []struct {
		g    Genre
		want string
	}{
		{Fiction, "Fiction"}, {Science, "Science"}, {History, "History"}, {Tech, "Tech"}, {Genre(9), "Genre(9)"},
	}
	for _, c := range cases {
		if got := genreName(c.g); got != c.want {
			t.Errorf("genreName(%d) = %q, want %q", c.g, got, c.want)
		}
	}
}

// Duyệt map cho thứ tự ngẫu nhiên; lặp nhiều lần để lộ ra nếu báo cáo quên sắp khoá.
func TestGenreReportDeterministic(t *testing.T) {
	counts := newFiveBookCatalog(t).CountByGenre()
	want := []string{"Fiction: 2", "Science: 1", "History: 1", "Tech: 1"}
	for range 50 {
		if got := GenreReport(counts); !slices.Equal(got, want) {
			t.Fatalf("GenreReport = %v, want %v", got, want)
		}
	}
}

func titlesOf(books []Book) []string {
	return slices.Collect(func(yield func(string) bool) {
		for _, b := range books {
			if !yield(b.Title) {
				return
			}
		}
	})
}

func TestCatalogSortedByYear(t *testing.T) {
	c := newFiveBookCatalog(t)

	t.Run("5 sách mẫu: năm giảm dần", func(t *testing.T) {
		want := []string{"Go", "Vũ trụ", "Dế Mèn phiêu lưu ký", "Số Đỏ", "Việt sử ký"}
		if got := titlesOf(c.SortedByYear()); !slices.Equal(got, want) {
			t.Errorf("SortedByYear = %v, want %v", got, want)
		}
	})

	t.Run("thứ tự gốc không đổi và kết quả là bản sao", func(t *testing.T) {
		sorted := c.SortedByYear()
		if c.books[0].Title != "Dế Mèn phiêu lưu ký" {
			t.Errorf("sách đầu của catalog = %q, want \"Dế Mèn phiêu lưu ký\"", c.books[0].Title)
		}
		sorted[0].Title = "đã sửa"
		if c.books[4].Title != "Go" {
			t.Error("sửa kết quả của SortedByYear làm đổi Catalog gốc: kết quả không phải bản sao")
		}
	})

	t.Run("cùng năm thì theo tên tăng dần", func(t *testing.T) {
		if err := c.Add(Book{ID: 6, ISBN: "9786041000006", Title: "An", Year: 2001}); err != nil {
			t.Fatal(err)
		}
		want := []string{"Go", "An", "Vũ trụ", "Dế Mèn phiêu lưu ký", "Số Đỏ", "Việt sử ký"}
		if got := titlesOf(c.SortedByYear()); !slices.Equal(got, want) {
			t.Errorf("SortedByYear = %v, want %v", got, want)
		}
	})
}

func TestCatalogByAuthor(t *testing.T) {
	c := newFiveBookCatalog(t)
	tests := []struct {
		name   string
		author string
		want   []Book
	}{
		{"có một sách", "Tô Hoài", []Book{fiveBooks()[0]}},
		{"không phân biệt hoa thường", "tô hoài", []Book{fiveBooks()[0]}},
		{"không có tác giả", "không có", []Book{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := c.ByAuthor(tc.author)
			if got == nil {
				t.Fatal("ByAuthor trả nil, want slice rỗng không nil")
			}
			if len(got) != len(tc.want) {
				t.Fatalf("len = %d, want %d", len(got), len(tc.want))
			}
			for i := range got {
				if got[i] != tc.want[i] { // Book so sánh được bằng ==
					t.Errorf("got[%d] = %v, want %v", i, got[i], tc.want[i])
				}
			}
		})
	}
}
