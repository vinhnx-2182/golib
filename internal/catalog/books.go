package catalog

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// ErrDuplicate báo thêm sách có ISBN đã tồn tại trong Catalog.
var ErrDuplicate = errors.New("trùng ISBN")

// Catalog là danh mục đầu sách: books giữ thứ tự thêm vào, byISBN là chỉ mục
// ISBN -> vị trí trong books để Find không phải duyệt cả slice.
// Hai trường luôn phải khớp nhau; chỉ Add và Remove được sửa chúng.
type Catalog struct {
	books  []Book
	byISBN map[string]int
}

// NewCatalog tạo Catalog rỗng.
func NewCatalog() *Catalog {
	return &Catalog{byISBN: make(map[string]int)}
}

// Len trả số đầu sách trong danh mục.
func (c *Catalog) Len() int { return len(c.books) }

// Add thêm sách vào cuối danh mục; trả lỗi bọc ErrDuplicate nếu ISBN đã có.
func (c *Catalog) Add(b Book) error {
	if _, ok := c.byISBN[b.ISBN]; ok {
		return fmt.Errorf("%w: %s", ErrDuplicate, b.ISBN)
	}
	c.books = append(c.books, b)
	c.byISBN[b.ISBN] = len(c.books) - 1
	return nil
}

// Find tìm sách theo ISBN qua chỉ mục. Không có thì trả (Book{}, false).
func (c *Catalog) Find(isbn string) (Book, bool) {
	i, ok := c.byISBN[isbn]
	if !ok {
		return Book{}, false
	}
	return c.books[i], true
}

// Remove xoá sách theo ISBN và trả true; ISBN không có thì trả false.
// Xoá một phần tử làm các phần tử phía sau dịch lên một vị trí, nên chỉ mục phải dựng lại.
func (c *Catalog) Remove(isbn string) bool {
	i := slices.IndexFunc(c.books, func(b Book) bool { return b.ISBN == isbn })
	if i < 0 {
		return false
	}
	c.books = slices.Delete(c.books, i, i+1)
	c.reindex()
	return true
}

// reindex dựng lại byISBN từ books.
func (c *Catalog) reindex() {
	clear(c.byISBN)
	for i, b := range c.books {
		c.byISBN[b.ISBN] = i
	}
}

// CountByGenre đếm số đầu sách theo thể loại; thể loại không có sách thì không có khoá.
func (c *Catalog) CountByGenre() map[Genre]int {
	counts := make(map[Genre]int)
	for _, b := range c.books {
		counts[b.Genre]++
	}
	return counts
}

// GroupByGenre gom sách theo thể loại, giữ thứ tự trong danh mục.
func (c *Catalog) GroupByGenre() map[Genre][]Book {
	groups := make(map[Genre][]Book)
	for _, b := range c.books {
		groups[b.Genre] = append(groups[b.Genre], b)
	}
	return groups
}

// genreName trả tên thể loại để in ra.
func genreName(g Genre) string {
	switch g {
	case Fiction:
		return "Fiction"
	case Science:
		return "Science"
	case History:
		return "History"
	case Tech:
		return "Tech"
	default:
		return fmt.Sprintf("Genre(%d)", int(g))
	}
}

// GenreReport trả mỗi thể loại một dòng "<Thể loại>: <số đầu sách>" theo thứ tự Genre tăng dần.
// Duyệt map trực tiếp cho thứ tự ngẫu nhiên mỗi lần chạy, nên phải sắp khoá trước.
func GenreReport(counts map[Genre]int) []string {
	lines := make([]string, 0, len(counts))
	for _, g := range slices.Sorted(maps.Keys(counts)) {
		lines = append(lines, fmt.Sprintf("%s: %d", genreName(g), counts[g]))
	}
	return lines
}

// SortedByYear trả bản sao danh sách sắp theo năm giảm dần, cùng năm thì theo tên tăng dần.
// Sắp trên bản sao (slices.Clone) để thứ tự gốc của Catalog không đổi.
func (c *Catalog) SortedByYear() []Book {
	out := slices.Clone(c.books)
	slices.SortFunc(out, func(a, b Book) int {
		return cmp.Or(
			cmp.Compare(b.Year, a.Year),
			cmp.Compare(a.Title, b.Title),
		)
	})
	return out
}

// ByAuthor trả các sách của tác giả name (không phân biệt hoa thường).
// Không có kết quả thì trả slice rỗng chứ không phải nil.
func (c *Catalog) ByAuthor(name string) []Book {
	out := make([]Book, 0)
	for _, b := range c.books {
		if strings.EqualFold(b.Author, name) {
			out = append(out, b)
		}
	}
	return out
}
