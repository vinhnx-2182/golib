package importer

import (
	"fmt"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

// parseLine tách một dòng "ISBN;Title" thành sách; dòng sai định dạng thì trả error
// (khác parseLine của cmd/golib ở Bài 8: ở đây kiểm tra độ dài nên không bao giờ panic).
func parseLine(line string) (catalog.Book, error) {
	isbn, title, ok := strings.Cut(line, ";")
	isbn, title = strings.TrimSpace(isbn), strings.TrimSpace(title)
	switch {
	case !ok:
		return catalog.Book{}, fmt.Errorf("parse %q: missing ';'", line)
	case isbn == "":
		return catalog.Book{}, fmt.Errorf("parse %q: empty ISBN", line)
	case title == "":
		return catalog.Book{}, fmt.Errorf("parse %q: empty title", line)
	}
	return catalog.Book{ISBN: isbn, Title: title, Copies: 1, Available: 1}, nil
}

// Result là kết quả một lần nhập: Added là số sách mới, Bad là số dòng sai định dạng.
// Dòng trùng ISBN đã có không tính vào cả hai.
type Result struct {
	Added, Bad int
}

func (r Result) String() string {
	return fmt.Sprintf("added=%d bad=%d", r.Added, r.Bad)
}

// ImportAll nhập các dòng vào st bằng workers goroutine (worker pool) và chờ xong mới trả về.
// Kết quả không phụ thuộc thứ tự các goroutine chạy: mỗi ISBN chỉ được thêm đúng một lần
// (SafeStore.Add atomic) và các bộ đếm dùng atomic.Int64.
func ImportAll(lines []string, workers int, st *SafeStore) Result {
	workers = max(workers, 1)

	jobs := make(chan string)
	var added, bad atomic.Int64

	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for line := range jobs { // thoát khi jobs đóng và đã cạn
				b, err := parseLine(line)
				switch {
				case err != nil:
					bad.Add(1)
				case st.Add(b):
					added.Add(1)
				}
			}
		})
	}

	for _, line := range lines {
		jobs <- line
	}
	close(jobs) // báo hết việc, nếu không các worker chờ mãi và wg.Wait() deadlock
	wg.Wait()

	return Result{Added: int(added.Load()), Bad: int(bad.Load())}
}
