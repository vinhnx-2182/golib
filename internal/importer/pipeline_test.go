package importer

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

func titles(books []catalog.Book) []string {
	var out []string
	for _, b := range books {
		out = append(out, b.Title)
	}
	slices.Sort(out)
	return out
}

func TestPipeline(t *testing.T) {
	lines := []string{"9786041234567;Go", "bad-line", "9786049876543;Rust", "9786040000001;C"}
	for _, workers := range []int{1, 3, 8} {
		t.Run(fmt.Sprintf("%d stage", workers), func(t *testing.T) {
			var got []catalog.Book
			for b := range Pipeline(context.Background(), lines, workers) {
				got = append(got, b)
			}
			// Thứ tự ra không xác định (fan-out) nên so sánh sau khi sắp xếp; dòng hỏng bị bỏ.
			if want := []string{"C", "Go", "Rust"}; !slices.Equal(titles(got), want) {
				t.Errorf("tiêu đề = %q, muốn %q", titles(got), want)
			}
		})
	}
}

func TestGroup(t *testing.T) {
	boom := errors.New("boom")

	t.Run("không lỗi", func(t *testing.T) {
		g, _ := WithContext(context.Background())
		g.Go(func() error { return nil })
		if err := g.Wait(); err != nil {
			t.Errorf("Wait = %v, muốn nil", err)
		}
	})
	t.Run("lỗi đầu tiên được trả và huỷ ctx cho tác vụ còn lại", func(t *testing.T) {
		g, ctx := WithContext(context.Background())
		g.Go(func() error { return boom })
		g.Go(func() error { <-ctx.Done(); return ctx.Err() }) // chỉ thoát nhờ bị huỷ
		if err := g.Wait(); !errors.Is(err, boom) {
			t.Errorf("Wait = %v, muốn boom (không phải context.Canceled)", err)
		}
	})
	t.Run("Wait huỷ ctx khi xong", func(t *testing.T) {
		g, ctx := WithContext(context.Background())
		g.Go(func() error { return nil })
		g.Wait()
		if ctx.Err() == nil {
			t.Error("ctx chưa bị huỷ sau Wait")
		}
	})
	t.Run("zero value dùng được", func(t *testing.T) {
		var g Group
		g.Go(func() error { return boom })
		if err := g.Wait(); !errors.Is(err, boom) {
			t.Errorf("Wait = %v", err)
		}
	})
}

func testSources() []Source {
	return []Source{
		{Name: "kho-a", Delay: 10 * time.Millisecond, Lines: []string{"9786041234567;Go", "bad-line", "9786049876543;Rust"}},
		{Name: "kho-b", Delay: 20 * time.Millisecond, Err: ErrChecksum},
		{Name: "kho-c", Delay: time.Hour, Lines: []string{"9786040000001;C"}},
	}
}

// Thời gian thật: kho-b lỗi ở 20ms nên huỷ kho-c (1 giờ); Wait trả "kho-b: checksum mismatch" rất nhanh.
func TestImportSources(t *testing.T) {
	st := NewSafeStore()
	start := time.Now()
	err := ImportSources(context.Background(), st, testSources())
	elapsed := time.Since(start)

	if err == nil || err.Error() != "kho-b: checksum mismatch" || !errors.Is(err, ErrChecksum) {
		t.Fatalf("err = %v, muốn kho-b: checksum mismatch", err)
	}
	if elapsed >= 100*time.Millisecond {
		t.Errorf("mất %v, muốn < 100ms (kho-c phải bị huỷ chứ không chờ 1 giờ)", elapsed)
	}
	if st.Len() != 2 { // kho-a: 2 dòng hợp lệ; kho-c bị huỷ nên không có "C"
		t.Errorf("kho có %d sách, muốn 2", st.Len())
	}
	if _, ok := st.Get("9786040000001"); ok {
		t.Error("sách của kho-c không được vào kho")
	}
}

// --- Bài 5: test đồng thời với testing/synctest (đồng hồ giả, mỗi test chạy trong một "bubble") ---

// timeout 5 giây trôi qua trong tích tắc thời gian thật; trong bubble, time.Since chính xác tuyệt đối.
func TestFetchTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		_, err := Fetch(ctx, "kho-c", time.Hour)

		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("err = %v, muốn context.DeadlineExceeded", err)
		}
		if got := time.Since(start); got != 5*time.Second {
			t.Errorf("time.Since(start) = %v, muốn đúng 5s", got)
		}
	})
}

// Lấy 1 phần tử rồi huỷ: mọi goroutine của pipeline phải thoát. synctest.Test chỉ trả về khi
// bubble không còn goroutine nào; nếu còn goroutine kẹt vĩnh viễn thì panic "deadlock".
func TestPipelineCancelNoLeak(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		lines := make([]string, 50)
		for i := range lines {
			lines[i] = fmt.Sprintf("978%010d;Sách %d", i, i)
		}
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		out := Pipeline(ctx, lines, 3)
		if _, ok := <-out; !ok {
			t.Fatal("pipeline đóng kênh trước khi có phần tử nào")
		}
		cancel()

		for range out { // kênh ra phải đóng được sau khi huỷ (tối đa vài phần tử còn dở)
		}
	})
}

// Trong bubble, synctest.Sleep(d) = time.Sleep(d) + synctest.Wait() (Go 1.27): chờ đồng hồ giả
// đi d rồi chờ mọi goroutine khác "lắng" lại, nên kiểm tra kết quả ngay sau đó là chắc chắn.
func TestImportSourcesFailFast(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		st := NewSafeStore()
		done := make(chan error, 1)
		go func() { done <- ImportSources(context.Background(), st, testSources()) }()

		synctest.Sleep(25 * time.Millisecond) // kho-a xong ở 10ms, kho-b lỗi ở 20ms, kho-c bị huỷ

		select {
		case err := <-done:
			if err == nil || err.Error() != "kho-b: checksum mismatch" {
				t.Errorf("err = %v", err)
			}
		default:
			t.Fatal("ImportSources chưa xong sau 25ms giả: kho-c (1 giờ) không bị huỷ?")
		}
		if st.Len() != 2 {
			t.Errorf("kho có %d sách, muốn 2", st.Len())
		}
	})
}
