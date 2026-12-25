// Command genbooks sinh books_100k.json: một mảng JSON 100.000 đầu sách để thử POST /books/import.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
)

const (
	fileName = "books_100k.json"
	count    = 100_000
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "lỗi:", err)
		os.Exit(1)
	}
	fmt.Printf("đã ghi %d sách vào %s\n", count, fileName)
}

func run() (err error) {
	f, err := os.Create(fileName)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	return writeBooks(f, count)
}

// writeBooks ghi mảng n sách, mỗi sách một dòng. ISBN bắt đầu bằng 979 nên không trùng sách mẫu (978).
func writeBooks(w io.Writer, n int) error {
	genres := [...]string{"fiction", "science", "history", "tech"}
	bw := bufio.NewWriter(w) // giữ lỗi ghi đầu tiên và trả ở Flush
	bw.WriteString("[\n")
	for i := range n {
		if i > 0 {
			bw.WriteString(",\n")
		}
		fmt.Fprintf(bw, `{"isbn":"979%010d","title":"Sách %d","author":"Tác giả %d","year":%d,"genre":%q,"copies":%d}`,
			i, i, i%500, 1950+i%75, genres[i%len(genres)], 1+i%5)
	}
	bw.WriteString("\n]\n")
	return bw.Flush()
}
