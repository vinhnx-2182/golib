package main

import (
	"errors"
	"fmt"
	"testing"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

func TestBorrowMessage(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want string
	}{
		{"không có sách", fmt.Errorf("ngữ cảnh: %w", catalog.ErrNotFound), "Không tìm thấy sách"},
		{"hết bản", fmt.Errorf("ngữ cảnh: %w", catalog.ErrNoCopies), "Sách đã hết bản"},
		{"quá giới hạn", fmt.Errorf("ngữ cảnh: %w", catalog.ErrLimitReached), "Đã mượn tối đa 3 cuốn"},
		{"lỗi lạ", errors.New("boom"), "Lỗi không xác định: boom"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := borrowMessage(c.err); got != c.want {
				t.Errorf("borrowMessage = %q, muốn %q", got, c.want)
			}
		})
	}
}
