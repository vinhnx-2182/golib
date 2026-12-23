package store

import (
	"embed"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// seedFS chứa dữ liệu mẫu, được nhúng vào binary lúc build.
//
//go:embed seed
var seedFS embed.FS

// InitData tạo dir/books.csv từ dữ liệu mẫu. File đã có thì giữ nguyên và trả created == false.
func InitData(dir string) (created bool, err error) {
	src, err := seedFS.Open("seed/books.csv")
	if err != nil {
		return false, err
	}
	defer src.Close()

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return false, err
	}
	path := filepath.Join(dir, "books.csv")
	// O_EXCL: kiểm tra tồn tại và tạo file trong một bước, không bao giờ ghi đè.
	dst, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, fs.ErrExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer func() {
		err = errors.Join(err, dst.Close())
		if err != nil {
			os.Remove(path) // file dở dang sẽ chặn lần init sau
			created = false
		}
	}()
	if _, err := io.Copy(dst, src); err != nil {
		return false, err
	}
	return true, nil
}
