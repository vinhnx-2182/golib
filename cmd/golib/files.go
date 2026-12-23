package main

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/vinhnx-2182/golib/internal/catalog"
	"github.com/vinhnx-2182/golib/internal/store"
)

// shop là trạng thái của CLI: MemoryStore giữ sách, byISBN tra ISBN sang ID của store,
// lib phục vụ lệnh lend (Bài 8).
type shop struct {
	st     *store.MemoryStore
	byISBN *store.Repo[string, int]
	lib    *catalog.Library
	loans  []catalog.Loan // phiếu của lệnh borrow, không lưu xuống file
}

func newShop() *shop {
	return &shop{
		st:     store.NewMemoryStore(),
		byISBN: store.NewRepo[string, int](),
		lib:    catalog.NewLibrary(),
	}
}

// find tra sách theo ISBN.
func (s *shop) find(isbn string) (catalog.Book, bool) {
	id, ok := s.byISBN.Get(isbn)
	if !ok {
		return catalog.Book{}, false
	}
	return s.st.Get(id)
}

// merge thêm sách mới; ISBN đã có thì cộng Copies và Available vào sách đang có.
func (s *shop) merge(b catalog.Book) {
	if old, ok := s.find(b.ISBN); ok {
		old.Copies += b.Copies
		old.Available += b.Available
		s.st.Update(old)
		return
	}
	added := s.st.Add(b)
	s.byISBN.Put(added.ISBN, added.ID)
	s.lib.AddBook(added)
}

// addBook xử lý "add isbn,tên,tác giả,năm,thể loại,số bản" (cú pháp CSV, nên tên có dấu phẩy
// thì đặt trong dấu nháy kép).
func (s *shop) addBook(out io.Writer, line string) {
	const usage = "cách dùng: add <isbn>,<tên>,<tác giả>,<năm>,<thể loại>,<số bản>"
	f, err := csv.NewReader(strings.NewReader(line)).Read()
	if err != nil || len(f) != 6 {
		fmt.Fprintln(out, usage)
		return
	}
	// ID do store cấp lại; sách mới có Available bằng Copies.
	b, err := store.ParseBook([]string{"0", f[0], f[1], f[2], f[3], f[4], f[5], f[5]})
	if err != nil {
		fmt.Fprintln(out, "lỗi:", err)
		return
	}
	if _, ok := s.find(b.ISBN); ok {
		fmt.Fprintln(out, "lỗi:", catalog.ErrDuplicate)
		return
	}
	s.merge(b)
	fmt.Fprintln(out, "đã thêm:", b.Title)
}

// importData nhập file CSV name, hoặc mọi file CSV nếu name là thư mục, rồi sao lưu từng file nhập được
// vào dataDir/backup. name chỉ được trỏ vào bên trong dataDir: os.Root từ chối "..", đường dẫn
// tuyệt đối và symlink dẫn ra ngoài. File lỗi được báo và bỏ qua (không nhập dòng nào của file đó).
func (s *shop) importData(out io.Writer, dataDir, name string) {
	root, err := os.OpenRoot(dataDir)
	if err != nil {
		fmt.Fprintln(out, "lỗi:", err)
		return
	}
	defer root.Close()

	// Chấp nhận cả "import" lẫn "data/import".
	name = strings.TrimPrefix(filepath.ToSlash(name), filepath.ToSlash(dataDir)+"/")
	info, err := root.Stat(name)
	if err != nil {
		fmt.Fprintln(out, "lỗi:", err)
		return
	}
	paths := []string{path.Clean(name)}
	if info.IsDir() {
		if paths, err = store.FindCSVIn(root.FS(), paths[0]); err != nil {
			fmt.Fprintln(out, "lỗi:", err)
			return
		}
	}

	books, files := 0, 0
	for _, p := range paths {
		list, err := readRootCSV(root, p)
		if err != nil {
			fmt.Fprintln(out, "lỗi:", err)
			continue
		}
		for _, b := range list {
			s.merge(b)
		}
		books += len(list)
		files++
		backup := filepath.Join(dataDir, "backup", path.Base(p))
		if err := store.CopyFile(backup, filepath.Join(dataDir, p)); err != nil {
			fmt.Fprintln(out, "lỗi sao lưu:", err)
		}
	}
	fmt.Fprintf(out, "đã nhập %d sách từ %d file\n", books, files)
}

// readRootCSV đọc một file catalog bên trong root.
func readRootCSV(root *os.Root, name string) ([]catalog.Book, error) {
	data, err := root.ReadFile(name)
	if err != nil {
		return nil, err
	}
	books, err := store.ReadBooks(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return books, nil
}

// initData tạo dataDir/books.csv từ dữ liệu mẫu nhúng trong binary; created == false nếu file đã có.
func initData(out io.Writer, dataDir string) (created bool, err error) {
	created, err = store.InitData(dataDir)
	if err != nil {
		return false, err
	}
	name := filepath.ToSlash(filepath.Join(dataDir, "books.csv"))
	if created {
		fmt.Fprintln(out, "đã tạo", name)
	} else {
		fmt.Fprintln(out, name, "đã tồn tại, bỏ qua")
	}
	return created, nil
}

// writeReport ghi mỗi sách một dòng vào path.
func writeReport(path string, books []catalog.Book) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, f.Close())
	}()

	w := bufio.NewWriter(f)
	for _, b := range books {
		fmt.Fprintln(w, b) // lỗi ghi được bufio.Writer giữ lại và trả ở Flush
	}
	return w.Flush()
}
