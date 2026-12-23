package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/vinhnx-2182/golib/internal/store"
)

// sampleDir tạo thư mục dữ liệu tạm chứa 5 sách mẫu, để test không ghi vào file thật.
func sampleDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if _, err := store.InitData(dir); err != nil {
		t.Fatal(err)
	}
	return dir
}

func runIn(t *testing.T, dir, in string) string {
	t.Helper()
	var out strings.Builder
	if err := run(strings.NewReader(in), &out, dir); err != nil {
		t.Fatalf("run trả lỗi: %v", err)
	}
	return out.String()
}

func TestRunPersist(t *testing.T) {
	dir := t.TempDir() // chưa có books.csv
	if got, want := runIn(t, dir, "list\n"), "GoLib v0.1\ntạm biệt\n"; got != want {
		t.Errorf("catalog rỗng: %q, muốn %q", got, want)
	}

	runIn(t, dir, "add 9786041000009,\"Đất rừng, phương Nam\",Đoàn Giỏi,1957,Fiction,2\nquit\n")
	got := runIn(t, dir, "list\nquit\n")
	if want := "1. Đất rừng, phương Nam [9786041000009] còn 2/2\n"; !strings.Contains(got, want) {
		t.Errorf("chạy lại: %q thiếu %q", got, want)
	}

	got = runIn(t, dir, "add 9786041000009,A,B,2000,Tech,1\nadd 123,A,B,2000,Tech,1\nadd x\n")
	for _, want := range []string{"trùng ISBN", "ISBN: must have 13 digits", "cách dùng: add"} {
		if !strings.Contains(got, want) {
			t.Errorf("%q thiếu %q", got, want)
		}
	}
}

func TestRunReportFile(t *testing.T) {
	dir := sampleDir(t)
	runIn(t, dir, "report\nquit\n")
	data, err := os.ReadFile(filepath.Join(dir, "report.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(data), "\n"); n != 5 {
		t.Errorf("report.txt có %d dòng, muốn 5:\n%s", n, data)
	}
}

func TestRunImportDir(t *testing.T) {
	dir := sampleDir(t)
	root := filepath.Join(dir, "import")
	const head = "id,isbn,title,author,year,genre,copies,available\n"
	files := map[string]string{
		"a.csv":        head + "1,9786041000005,Go,Alan Donovan,2015,Tech,3,1\n", // trùng ISBN
		"kho/b.csv":    head + "1,9786041000007,Rust,Klabnik,2018,Tech,1,1\n",
		"kho/bad.csv":  head + "1,123,X,Y,2000,Tech,1,1\n",
		".cache/c.csv": head + "1,9786041000008,C,K&R,1978,Tech,1,1\n",
		"note.txt":     "ghi chú",
	}
	for name, content := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	got := runIn(t, dir, "import import\nlist\nquit\n")
	for _, want := range []string{
		"đã nhập 2 sách từ 2 file",
		"bad.csv: dòng 2",
		"5. Go [9786041000005] còn 3/5",
		"6. Rust [9786041000007] còn 1/1",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output thiếu %q:\n%s", want, got)
		}
	}

	entries, err := os.ReadDir(filepath.Join(dir, "backup"))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	if want := []string{"a.csv", "b.csv"}; !slices.Equal(names, want) {
		t.Errorf("backup = %q, muốn %q", names, want)
	}
}

func TestImportOutsideData(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "data")
	secret := filepath.Join(parent, "secret.csv")
	if err := os.WriteFile(secret, []byte("bí mật"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := store.InitData(dir); err != nil {
		t.Fatal(err)
	}

	names := []string{"../secret.csv", "data/../../secret.csv"}
	if err := os.Symlink(secret, filepath.Join(dir, "evil")); err != nil {
		t.Logf("bỏ qua ca symlink: %v", err)
	} else {
		names = append(names, "evil")
	}
	for _, name := range names {
		got := runIn(t, dir, "import "+name+"\n")
		if !strings.Contains(got, "path escapes from parent") {
			t.Errorf("import %s: %q, muốn lỗi path escapes from parent", name, got)
		}
	}
}

func TestInit(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	path := filepath.Join(dir, "books.csv")

	// init trong menu rồi quit không được làm mất dữ liệu mẫu.
	runIn(t, dir, "init\nquit\n")
	first, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(first), "\n"); n != 6 {
		t.Fatalf("books.csv có %d dòng, muốn 6", n)
	}

	var out strings.Builder
	if err := start(t.Context(), []string{"init"}, nil, &out, dir); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "books.csv đã tồn tại, bỏ qua") {
		t.Errorf("init lần hai: %q", out.String())
	}
	if second, err := os.ReadFile(path); err != nil || string(second) != string(first) {
		t.Errorf("init lần hai đổi file: %q, %v", second, err)
	}
}
