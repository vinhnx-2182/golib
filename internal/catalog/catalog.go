// Package catalog quản lý danh mục đầu sách của GoLib.
package catalog

import (
	"fmt"
	"strings"
)

// MaxLoans là số sách tối đa một bạn đọc được mượn cùng lúc.
const MaxLoans = 3

var titles []string

func init() {
	fmt.Println("catalog: init")
}

// Add thêm một đầu sách vào danh mục sau khi chuẩn hoá tiêu đề.
func Add(title string) {
	titles = append(titles, normalize(title))
}

// Count trả về số đầu sách đang có trong danh mục.
func Count() int {
	return len(titles)
}

func normalize(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
