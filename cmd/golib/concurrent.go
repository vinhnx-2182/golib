package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/vinhnx-2182/golib/internal/catalog"
	"github.com/vinhnx-2182/golib/internal/importer"
)

// readDelay là thời gian giả lập đọc một nguồn dữ liệu.
const readDelay = 100 * time.Millisecond

// syncWriter khoá mutex quanh mỗi lần ghi để nhiều goroutine cùng in ra một io.Writer
// (strings.Builder, bytes.Buffer... không an toàn khi ghi đồng thời) mà không có data race.
type syncWriter struct {
	mu sync.Mutex
	w  io.Writer
}

func (s *syncWriter) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.w.Write(p)
}

// readSource giả lập đọc một nguồn: in tên rồi ngủ readDelay.
func readSource(out io.Writer, name string) {
	fmt.Fprintln(out, "đang nhập", name)
	time.Sleep(readDelay)
}

// importSequential đọc lần lượt từng nguồn: tổng thời gian ≈ số nguồn × readDelay.
func importSequential(out io.Writer, names []string) {
	for _, name := range names {
		readSource(out, name)
	}
	fmt.Fprintln(out, "xong")
}

// importGo là phiên bản đầu: mỗi nguồn một goroutine bằng wg.Go (Go 1.25+), in "xong" sau wg.Wait().
// Thứ tự các dòng "đang nhập" không xác định, nhưng "xong" luôn là dòng cuối vì Wait chờ hết.
func importGo(out io.Writer, names []string) {
	w := &syncWriter{w: out}
	var wg sync.WaitGroup
	for _, name := range names {
		wg.Go(func() { readSource(w, name) })
	}
	wg.Wait()
	fmt.Fprintln(out, "xong")
}

// importAdd là phiên bản thứ hai: làm tay những gì wg.Go làm hộ, tức wg.Add(1) trước khi chạy
// goroutine (ở goroutine cha, không phải trong goroutine con) và defer wg.Done() trong goroutine con.
func importAdd(out io.Writer, names []string) {
	w := &syncWriter{w: out}
	var wg sync.WaitGroup
	for _, name := range names {
		wg.Add(1)
		go func() {
			defer wg.Done()
			readSource(w, name)
		}()
	}
	wg.Wait()
	fmt.Fprintln(out, "xong")
}

// timeImport đo tổng thời gian của bản tuần tự và bản đồng thời (không in từng nguồn).
func timeImport(names []string) (seq, conc time.Duration) {
	start := time.Now()
	importSequential(io.Discard, names)
	seq = time.Since(start)

	start = time.Now()
	importAdd(io.Discard, names)
	conc = time.Since(start)
	return seq, conc
}

// demoTimeImport in thời gian hai bản, làm tròn 10ms cho dễ đọc.
func demoTimeImport(out io.Writer, names []string) {
	seq, conc := timeImport(names)
	fmt.Fprintln(out, "tuần tự:", seq.Round(10*time.Millisecond))
	fmt.Fprintln(out, "đồng thời:", conc.Round(10*time.Millisecond))
}

// gen gửi từng dòng ra channel rồi đóng channel, để người nhận dùng for range và tự dừng.
// Người gửi (không phải người nhận) là bên đóng channel.
func gen(lines ...string) <-chan string {
	ch := make(chan string)
	go func() {
		defer close(ch)
		for _, l := range lines {
			ch <- l
		}
	}()
	return ch
}

// fetchSource giả lập tải một nguồn mất d; hết hạn hoặc bị huỷ trước đó thì trả lỗi bọc ctx.Err() bằng %w.
// Cài đặt nằm ở importer.Fetch (dùng chung với ImportSources của Bài 9 Tầng B).
func fetchSource(ctx context.Context, name string, d time.Duration) (string, error) {
	return importer.Fetch(ctx, name, d)
}

// demoGen in mọi dòng của gen bằng for range.
func demoGen(out io.Writer) {
	for line := range gen("dòng 1", "dòng 2", "dòng 3") {
		fmt.Fprintln(out, line)
	}
}

// demoFetch gọi fetchSource với timeout 100ms cho hai nguồn (50ms và 300ms), rồi đọc channel notify
// rỗng bằng select có default: không có gì để nhận thì chạy default thay vì chặn (không deadlock).
func demoFetch(out io.Writer) {
	for _, src := range []struct {
		name string
		d    time.Duration
	}{{"kho-a", 50 * time.Millisecond}, {"kho-b", 300 * time.Millisecond}} {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		data, err := fetchSource(ctx, src.name, src.d)
		cancel()
		if err != nil {
			fmt.Fprintln(out, err)
			fmt.Fprintln(out, "errors.Is(err, context.DeadlineExceeded):", errors.Is(err, context.DeadlineExceeded))
			continue
		}
		fmt.Fprintln(out, data)
	}

	notify := make(chan string)
	select {
	case msg := <-notify:
		fmt.Fprintln(out, "thông báo:", msg)
	default:
		fmt.Fprintln(out, "chưa có thông báo")
	}
}

// demoPipeline (Bài 9 Tầng B) chạy fan-out 3 stage parse trên 4 dòng (một dòng hỏng) và in các tiêu đề
// theo thứ tự chữ cái: thứ tự ra của pipeline không xác định nên phải sắp xếp để in ổn định.
func demoPipeline(out io.Writer) {
	lines := []string{"9786041234567;Go", "bad-line", "9786049876543;Rust", "9786040000001;C"}
	var books []catalog.Book
	for b := range importer.Pipeline(context.Background(), lines, 3) {
		books = append(books, b)
	}
	slices.SortFunc(books, func(a, b catalog.Book) int { return strings.Compare(a.Title, b.Title) })
	for _, b := range books {
		fmt.Fprintln(out, b.Title)
	}
}

// demoSources (Bài 9 Tầng B) nhập ba nguồn giả lập bằng importer.Group: kho-a (10ms) thành công,
// kho-b (20ms) lỗi checksum nên huỷ kho-c (1 giờ); Wait trả lỗi của kho-b gần như tức thì.
func demoSources(out io.Writer) {
	st := importer.NewSafeStore()
	err := importer.ImportSources(context.Background(), st, []importer.Source{
		{Name: "kho-a", Delay: 10 * time.Millisecond, Lines: []string{"9786041234567;Go", "9786049876543;Rust"}},
		{Name: "kho-b", Delay: 20 * time.Millisecond, Err: importer.ErrChecksum},
		{Name: "kho-c", Delay: time.Hour, Lines: []string{"9786040000001;C"}},
	})
	fmt.Fprintln(out, "lỗi:", err)
	fmt.Fprintln(out, "đã nhập", st.Len(), "sách")
}
