package main

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

// captureLog chuyển slog mặc định vào buffer trong một test.
func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	old := slog.Default()
	var buf bytes.Buffer
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })
	return &buf
}

// Huỷ ctx (Ctrl+C) phải dừng cả vòng menu lẫn vòng nhắc dù stdin vẫn đang mở.
func TestServeRemindsUntilCancelled(t *testing.T) {
	fixNow(t) // 01/12/2026
	logs := captureLog(t)
	dir := sampleDir(t)

	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		in, w := io.Pipe()
		var out strings.Builder
		done := make(chan error)
		go func() { done <- serve(ctx, in, &out, dir, time.Hour) }()

		// Mượn ngày 17/11 thì hạn là 01/12 (hôm nay), mượn hôm nay thì hạn còn 14 ngày.
		io.WriteString(w, "borrow 1 --date 2026-11-17\nborrow 3\n")
		synctest.Sleep(2*time.Hour + time.Minute)
		cancel()
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		w.Close() // để goroutine đọc thoát khỏi Read

		if !strings.HasSuffix(out.String(), "tạm biệt\n") {
			t.Errorf("không thoát bằng lời chào: %q", out.String())
		}
	})

	got := logs.String()
	if n := strings.Count(got, `level=INFO msg="sắp đến hạn" phiếu=1`); n != 2 {
		t.Errorf("nhắc phiếu 1 %d lần, muốn 2:\n%s", n, got)
	}
	if strings.Contains(got, "phiếu=2") {
		t.Errorf("nhắc cả phiếu còn 14 ngày:\n%s", got)
	}
}

func TestStartRemindEveryInvalid(t *testing.T) {
	for _, value := range []string{"abc", "0s", "-1s"} {
		err := start(t.Context(), []string{"--remind-every", value}, strings.NewReader(""), io.Discard, t.TempDir())
		if err == nil || !strings.Contains(err.Error(), "--remind-every") {
			t.Errorf("--remind-every %s: lỗi = %v", value, err)
		}
	}
}
