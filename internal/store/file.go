package store

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

// LoadFile đọc catalog từ file CSV. File chưa tồn tại cho catalog rỗng, lỗi khác được trả về.
func LoadFile(path string) ([]catalog.Book, error) {
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close() // chỉ đọc nên lỗi Close không làm mất dữ liệu

	books, err := ReadBooks(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return books, nil
}

// SaveFile ghi catalog vào path một cách nguyên tử, tạo thư mục cha nếu thiếu.
func SaveFile(path string, books []catalog.Book) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return WriteFileAtomic(path, func(w io.Writer) error {
		return WriteBooks(w, books)
	})
}

// WriteFileAtomic ghi nội dung do write tạo ra vào một file tạm cùng thư mục rồi đổi tên đè lên path.
// Lỗi ở bất kỳ bước nào thì path giữ nguyên nội dung cũ và file tạm bị xoá.
// File tạm phải cùng thư mục vì Rename không chuyển được giữa hai ổ đĩa.
func WriteFileAtomic(path string, write func(io.Writer) error) (err error) {
	f, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	closed := false
	defer func() {
		if err == nil {
			return
		}
		if !closed {
			err = errors.Join(err, f.Close())
		}
		err = errors.Join(err, os.Remove(f.Name()))
	}()

	if err := write(f); err != nil {
		return err
	}
	if err := f.Chmod(0o644); err != nil { // CreateTemp tạo file 0600
		return err
	}
	if err := f.Sync(); err != nil { // dữ liệu phải xuống đĩa trước khi đổi tên
		return err
	}
	closed = true
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

// FindCSV trả các file .csv dưới root, bỏ qua thư mục con có tên bắt đầu bằng dấu chấm.
func FindCSV(root string) ([]string, error) {
	paths, err := FindCSVIn(os.DirFS(root), ".")
	for i, p := range paths {
		paths[i] = filepath.Join(root, p)
	}
	return paths, err
}

// FindCSVIn là FindCSV trên một fs.FS (ví dụ os.Root.FS), tìm dưới thư mục dir.
func FindCSVIn(fsys fs.FS, dir string) ([]string, error) {
	var paths []string
	err := fs.WalkDir(fsys, dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		switch {
		case d.IsDir() && p != dir && strings.HasPrefix(d.Name(), "."):
			return fs.SkipDir
		case !d.IsDir() && strings.EqualFold(path.Ext(p), ".csv"):
			paths = append(paths, p)
		}
		return nil
	})
	return paths, err
}

// CopyFile chép src sang dst (ghi đè), tạo thư mục cha nếu thiếu.
// dst trùng chính src thì không làm gì, vì os.Create sẽ xoá trắng nguồn trước khi chép.
func CopyFile(dst, src string) (err error) {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	if dstInfo, statErr := os.Stat(dst); statErr == nil {
		srcInfo, err := in.Stat()
		if err != nil {
			return err
		}
		if os.SameFile(srcInfo, dstInfo) {
			return nil
		}
	}

	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, out.Close())
	}()
	_, err = io.Copy(out, in)
	return err
}
