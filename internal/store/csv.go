package store

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

// csvHeader là dòng tiêu đề của file catalog, cũng là thứ tự 8 cột.
var csvHeader = []string{"id", "isbn", "title", "author", "year", "genre", "copies", "available"}

// ReadBooks đọc catalog CSV (dòng đầu là tiêu đề). Đầu vào rỗng cho catalog rỗng.
// Gặp dòng sai thì trả lỗi kèm số dòng và không trả sách nào.
func ReadBooks(r io.Reader) ([]catalog.Book, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = len(csvHeader)

	header, err := cr.Read()
	if errors.Is(err, io.EOF) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("đọc tiêu đề CSV: %w", err)
	}
	if !slices.Equal(header, csvHeader) {
		return nil, fmt.Errorf("dòng 1: tiêu đề %q, muốn %q", header, csvHeader)
	}

	var books []catalog.Book
	for {
		record, err := cr.Read()
		if errors.Is(err, io.EOF) {
			return books, nil
		}
		if err != nil {
			return nil, fmt.Errorf("đọc CSV: %w", err) // *csv.ParseError đã có số dòng
		}
		b, err := ParseBook(record)
		if err != nil {
			line, _ := cr.FieldPos(0)
			return nil, fmt.Errorf("dòng %d: %w", line, err)
		}
		books = append(books, b)
	}
}

// ParseBook chuyển một bản ghi 8 cột (theo thứ tự csvHeader) thành Book đã kiểm tra hợp lệ.
func ParseBook(record []string) (catalog.Book, error) {
	if len(record) != len(csvHeader) {
		return catalog.Book{}, csv.ErrFieldCount
	}
	b := catalog.Book{ISBN: record[1], Title: record[2], Author: record[3]}

	for _, f := range []struct {
		col int
		dst *int
	}{{0, &b.ID}, {4, &b.Year}, {6, &b.Copies}, {7, &b.Available}} {
		n, err := strconv.Atoi(record[f.col])
		if err != nil {
			return catalog.Book{}, fmt.Errorf("cột %s: %q không phải số: %w", csvHeader[f.col], record[f.col], err)
		}
		*f.dst = n
	}

	genre, err := parseGenre(record[5])
	if err != nil {
		return catalog.Book{}, err
	}
	b.Genre = genre

	if err := b.Validate(); err != nil {
		return catalog.Book{}, err
	}
	return b, nil
}

// parseGenre là chiều ngược của Genre.String.
func parseGenre(name string) (catalog.Genre, error) {
	for g := catalog.Fiction; g.Valid(); g++ {
		if g.String() == name {
			return g, nil
		}
	}
	return 0, fmt.Errorf("thể loại lạ: %q", name)
}

// WriteBooks ghi dòng tiêu đề rồi mỗi sách một dòng.
func WriteBooks(w io.Writer, books []catalog.Book) error {
	cw := csv.NewWriter(w)
	records := [][]string{csvHeader}
	for _, b := range books {
		records = append(records, []string{
			strconv.Itoa(b.ID), b.ISBN, b.Title, b.Author, strconv.Itoa(b.Year),
			b.Genre.String(), strconv.Itoa(b.Copies), strconv.Itoa(b.Available),
		})
	}
	// WriteAll tự Flush và trả lỗi ghi.
	if err := cw.WriteAll(records); err != nil {
		return fmt.Errorf("ghi CSV: %w", err)
	}
	return nil
}
