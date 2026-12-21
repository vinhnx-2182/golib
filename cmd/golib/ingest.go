package main

import (
	"fmt"
	"strings"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

// parseLine tách một dòng "ISBN;Title" thành sách. Cố ý KHÔNG kiểm tra độ dài kết quả của Split
// để dòng thiếu dấu ';' làm parts[1] panic (index out of range), phục vụ bài tập recover.
func parseLine(line string) catalog.Book {
	parts := strings.Split(line, ";")
	return catalog.Book{ISBN: parts[0], Title: parts[1]}
}

// safeParse gọi parseLine và biến panic thành error. Kết quả đặt tên (b, err) là bắt buộc:
// hàm defer chạy sau câu return nên chỉ có thể gán err qua biến có tên; panic thì b giữ giá trị 0.
func safeParse(line string) (b catalog.Book, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("parse %q: %v", line, r)
		}
	}()
	return parseLine(line), nil
}

// importLines nhập từng dòng bằng safeParse, trả các sách nhập được và lỗi của từng dòng hỏng.
func importLines(lines []string) (books []catalog.Book, errs []error) {
	for _, line := range lines {
		b, err := safeParse(line)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		books = append(books, b)
	}
	return books, errs
}
