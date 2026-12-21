package importer

import (
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

// makeLines dựng 1000 dòng hợp lệ trong đó 900 ISBN khác nhau (100 dòng lặp lại ISBN), thêm 2 dòng hỏng.
func makeLines() []string {
	lines := make([]string, 0, 1002)
	for i := range 1000 {
		n := i % 900 // 0..899, nên i = 900..999 trùng i = 0..99
		lines = append(lines, fmt.Sprintf("978%010d;Sách %d", n, n))
	}
	return append(lines, "bad-line", "9780000000000;")
}

func TestImportAll(t *testing.T) {
	lines := makeLines()
	for _, workers := range []int{1, 4, 16} {
		t.Run(fmt.Sprintf("%d worker", workers), func(t *testing.T) {
			st := NewSafeStore()
			res := ImportAll(lines, workers, st)
			t.Log(res)
			if res != (Result{Added: 900, Bad: 2}) {
				t.Errorf("ImportAll = %v, muốn added=900 bad=2", res)
			}
			if st.Len() != 900 {
				t.Errorf("kho có %d sách, muốn 900", st.Len())
			}
			if b, ok := st.Get("9780000000042"); !ok || b.Title != "Sách 42" {
				t.Errorf("Get(...42) = %+v, %v", b, ok)
			}
		})
	}
}

func TestImportAllEdgeCases(t *testing.T) {
	st := NewSafeStore()
	if res := ImportAll(nil, 4, st); res != (Result{}) {
		t.Errorf("không có dòng nào: %v", res)
	}
	if res := ImportAll([]string{"1;A"}, 0, st); res.Added != 1 { // workers <= 0 được nâng lên 1
		t.Errorf("workers = 0: %v", res)
	}
}

func TestParseLine(t *testing.T) {
	cases := []struct {
		line    string
		wantErr string // rỗng = hợp lệ
	}{
		{"9786041234567;Go", ""},
		{" 9786041234567 ; Go ", ""},
		{"bad-line", "missing ';'"},
		{";Go", "empty ISBN"},
		{"9786041234567;", "empty title"},
		{"", "missing ';'"},
	}
	for _, c := range cases {
		t.Run(c.line, func(t *testing.T) {
			b, err := parseLine(c.line)
			if c.wantErr == "" {
				if err != nil || b.ISBN != "9786041234567" || b.Title != "Go" {
					t.Errorf("parseLine = %+v, %v", b, err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), c.wantErr) {
				t.Errorf("err = %v, muốn chứa %q", err, c.wantErr)
			}
		})
	}
}

// TestCounterRace: nhiều goroutine cùng tăng một bộ đếm. Bản n++ là data race (đọc-cộng-ghi
// không atomic nên mất lần cộng); bản atomic.Int64 đúng và sạch với go test -race.
func TestCounterRace(t *testing.T) {
	const goroutines, perG = 100, 1000
	var n atomic.Int64
	var wg sync.WaitGroup
	for range goroutines {
		wg.Go(func() {
			for range perG {
				n.Add(1)
			}
		})
	}
	wg.Wait()
	if got := n.Load(); got != goroutines*perG {
		t.Errorf("n = %d, muốn %d", got, goroutines*perG)
	}
}
