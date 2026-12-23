package store

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

func TestLoadSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data", "books.csv")

	got, err := LoadFile(path)
	if err != nil || len(got) != 0 {
		t.Fatalf("file chưa có: LoadFile = %v, %v; muốn rỗng, nil", got, err)
	}

	want := []catalog.Book{{ID: 1, ISBN: "9786041000001", Title: "Go", Year: 2015, Genre: catalog.Tech, Copies: 2, Available: 1}}
	if err := SaveFile(path, want); err != nil {
		t.Fatal(err)
	}
	got, err = LoadFile(path)
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("LoadFile = %v, %v; muốn %v", got, err, want)
	}

	// Lỗi không phải "không tồn tại" (đường dẫn là thư mục) phải được trả về.
	if _, err := LoadFile(t.TempDir()); err == nil {
		t.Error("LoadFile(thư mục) không trả lỗi")
	}
}

// writeTree tạo các file dưới dir, nội dung mỗi file là chính đường dẫn tương đối của nó.
func writeTree(t *testing.T, dir string, names ...string) {
	t.Helper()
	for _, name := range names {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(name), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestFindCSV(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, "a.csv", "kho/b.csv", ".cache/c.csv", "note.txt")

	got, err := FindCSV(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{filepath.Join(root, "a.csv"), filepath.Join(root, "kho", "b.csv")}
	if !slices.Equal(got, want) {
		t.Errorf("FindCSV = %q, muốn %q", got, want)
	}
}

func TestCopyFile(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, "a.csv")
	src := filepath.Join(dir, "a.csv")

	for _, dst := range []string{filepath.Join(dir, "backup", "a.csv"), src} {
		if err := CopyFile(dst, src); err != nil {
			t.Fatal(err)
		}
		if got, err := os.ReadFile(dst); err != nil || string(got) != "a.csv" {
			t.Errorf("%s = %q, %v; muốn %q", dst, got, err, "a.csv")
		}
	}
}

func TestWriteFileAtomic(t *testing.T) {
	text := func(content string, err error) func(io.Writer) error {
		return func(w io.Writer) error {
			io.WriteString(w, content)
			return err
		}
	}
	// checkOld đòi dir chỉ còn books.csv với nội dung cũ, không còn file .tmp-*.
	checkOld := func(t *testing.T, dir string) {
		t.Helper()
		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) != 1 || entries[0].Name() != "books.csv" {
			t.Errorf("ReadDir = %v, %v; muốn chỉ books.csv", entries, err)
		}
		if got, err := os.ReadFile(filepath.Join(dir, "books.csv")); err != nil || string(got) != "cũ" {
			t.Errorf("books.csv = %q, %v; muốn %q", got, err, "cũ")
		}
	}
	setup := func(t *testing.T) (dir, path string) {
		t.Helper()
		dir = t.TempDir()
		path = filepath.Join(dir, "books.csv")
		if err := WriteFileAtomic(path, text("cũ", nil)); err != nil {
			t.Fatal(err)
		}
		return dir, path
	}

	t.Run("ghi lỗi giữa chừng", func(t *testing.T) {
		dir, path := setup(t)
		boom := errors.New("hết đĩa")
		if err := WriteFileAtomic(path, text("dở dang", boom)); !errors.Is(err, boom) {
			t.Fatalf("lỗi = %v, muốn %v", err, boom)
		}
		checkOld(t, dir)
	})

	t.Run("thư mục không tồn tại", func(t *testing.T) {
		dir, _ := setup(t)
		if err := WriteFileAtomic(filepath.Join(dir, "không-có", "books.csv"), text("mới", nil)); err == nil {
			t.Fatal("không trả lỗi")
		}
		checkOld(t, dir)
	})

	t.Run("thư mục chỉ đọc", func(t *testing.T) {
		dir, path := setup(t)
		if err := os.Chmod(dir, 0o555); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { os.Chmod(dir, 0o755) })
		if probe, err := os.CreateTemp(dir, "probe"); err == nil {
			probe.Close()
			os.Remove(probe.Name())
			t.Skip("hệ điều hành vẫn cho tạo file (Windows, hoặc chạy bằng root)")
		}
		if err := WriteFileAtomic(path, text("mới", nil)); err == nil {
			t.Fatal("không trả lỗi")
		}
		checkOld(t, dir)
	})
}
