package main

import (
	"strings"
	"testing"
)

func TestSafeParse(t *testing.T) {
	t.Run("dòng đúng", func(t *testing.T) {
		b, err := safeParse("9786041234567;Go")
		if err != nil || b.ISBN != "9786041234567" || b.Title != "Go" {
			t.Errorf("safeParse = %+v, %v", b, err)
		}
	})
	t.Run("dòng thiếu dấu chấm phẩy: panic thành error", func(t *testing.T) {
		b, err := safeParse("bad-line")
		if err == nil || !strings.Contains(err.Error(), "index out of range [1] with length 1") {
			t.Fatalf("err = %v, muốn lỗi index out of range", err)
		}
		if b.ISBN != "" || b.Title != "" {
			t.Errorf("sách phải là giá trị 0 khi lỗi, got %+v", b)
		}
	})
}

func TestImportLines(t *testing.T) {
	books, errs := importLines([]string{"9786041234567;Go", "bad-line", "9786049876543;Rust"})
	if len(books) != 2 || len(errs) != 1 {
		t.Fatalf("nhập được %d sách, %d lỗi; muốn 2 và 1", len(books), len(errs))
	}
	if books[1].Title != "Rust" {
		t.Errorf("sách thứ hai = %q, muốn Rust (lỗi ở giữa không được làm dừng cả lô)", books[1].Title)
	}
}
