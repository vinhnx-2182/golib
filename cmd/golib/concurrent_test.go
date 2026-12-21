package main

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

var khos = []string{"kho-a.csv", "kho-b.csv", "kho-c.csv"}

// Hai phiên bản đồng thời phải in đủ 3 dòng "đang nhập" (thứ tự bất kỳ) và "xong" là dòng cuối.
func TestImportConcurrentOutput(t *testing.T) {
	versions := map[string]func(out *strings.Builder){
		"wg.Go":               func(out *strings.Builder) { importGo(out, khos) },
		"wg.Add + defer Done": func(out *strings.Builder) { importAdd(out, khos) },
	}
	for name, f := range versions {
		t.Run(name, func(t *testing.T) {
			var out strings.Builder
			f(&out)
			lines := strings.Split(strings.TrimSpace(out.String()), "\n")
			if len(lines) != 4 || lines[3] != "xong" {
				t.Fatalf("output = %q, muốn 3 dòng đang nhập rồi xong", lines)
			}
			got := lines[:3]
			slices.Sort(got)
			want := []string{"đang nhập kho-a.csv", "đang nhập kho-b.csv", "đang nhập kho-c.csv"}
			if !slices.Equal(got, want) {
				t.Errorf("các dòng đang nhập = %q, muốn %q", got, want)
			}
		})
	}
}

// Tuần tự ≈ 300ms, đồng thời ≈ 100ms; chặn rộng để không flaky trên máy chậm.
func TestTimeImport(t *testing.T) {
	seq, conc := timeImport(khos)
	if seq < 3*readDelay {
		t.Errorf("tuần tự = %v, muốn >= %v", seq, 3*readDelay)
	}
	if conc < readDelay || conc >= 2*readDelay+50*time.Millisecond {
		t.Errorf("đồng thời = %v, muốn khoảng %v", conc, readDelay)
	}
	if conc >= seq {
		t.Errorf("đồng thời (%v) phải nhanh hơn tuần tự (%v)", conc, seq)
	}
}

func TestGen(t *testing.T) {
	var got []string
	for s := range gen("a", "b", "c") {
		got = append(got, s)
	}
	if !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Errorf("gen = %q", got)
	}
	// Không có dòng nào: channel vẫn đóng, for range kết thúc ngay.
	for range gen() {
		t.Error("gen() không có dòng nào nhưng vẫn gửi giá trị")
	}
}

func TestFetchSource(t *testing.T) {
	t.Run("kịp hạn", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		got, err := fetchSource(ctx, "a", 5*time.Millisecond)
		if err != nil || got != "dữ liệu từ a" {
			t.Errorf("fetchSource = %q, %v", got, err)
		}
	})
	t.Run("quá hạn", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()
		_, err := fetchSource(ctx, "b", time.Second)
		if err == nil || err.Error() != "fetch b: context deadline exceeded" {
			t.Fatalf("err = %v", err)
		}
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Error("errors.Is(err, context.DeadlineExceeded) = false, muốn true")
		}
	})
	t.Run("bị huỷ", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := fetchSource(ctx, "c", time.Second); !errors.Is(err, context.Canceled) {
			t.Errorf("err = %v, muốn context.Canceled", err)
		}
	})
}
