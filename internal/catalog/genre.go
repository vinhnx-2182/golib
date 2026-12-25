package catalog

import (
	"encoding"
	"fmt"
	"strings"
)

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

// MarshalText cho ra tên viết thường ("tech"); encoding/json dùng nó để ghi Genre thành chuỗi.
func (g Genre) MarshalText() ([]byte, error) {
	if !g.Valid() {
		return nil, fmt.Errorf("thể loại không hợp lệ: %s", g)
	}
	return []byte(strings.ToLower(g.String())), nil
}

// UnmarshalText chỉ nhận đúng fiction, science, history, tech; giá trị khác trả *ValidationError và không đổi g.
func (g *Genre) UnmarshalText(text []byte) error {
	for i, name := range genreNames {
		if string(text) == strings.ToLower(name) {
			*g = Genre(i)
			return nil
		}
	}
	return &ValidationError{"genre", fmt.Sprintf("%q must be one of fiction|science|history|tech", text)}
}

// Kiểm tra lúc biên dịch: Genre thoả fmt.Stringer và hai interface của encoding.
var (
	_ fmt.Stringer             = Genre(0)
	_ encoding.TextMarshaler   = Genre(0)
	_ encoding.TextUnmarshaler = (*Genre)(nil)
)
