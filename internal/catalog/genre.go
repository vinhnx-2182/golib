package catalog

import "fmt"

// Genre là thể loại của đầu sách.
type Genre int

const (
	Fiction Genre = iota
	Science
	History
	Tech
)

var genreNames = [...]string{
	Fiction: "Fiction",
	Science: "Science",
	History: "History",
	Tech:    "Tech",
}

// Valid cho biết g là một trong bốn thể loại đã khai báo.
func (g Genre) Valid() bool {
	return g >= Fiction && g <= Tech
}

// String trả tên thể loại; giá trị ngoài khoảng trả "Genre(n)".
func (g Genre) String() string {
	if !g.Valid() {
		// Ép về int: nếu in thẳng g bằng %v hoặc %s thì fmt gọi lại String và lặp vô hạn.
		return fmt.Sprintf("Genre(%d)", int(g))
	}
	return genreNames[g]
}

// Kiểm tra lúc biên dịch: Genre thoả fmt.Stringer.
var _ fmt.Stringer = Genre(0)
