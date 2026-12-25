package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/vinhnx-2182/golib/internal/store"
)

func TestHealthCtx(t *testing.T) {
	t.Run("server ngủ 3 giây thì hết hạn sau 2 giây", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-time.After(3 * time.Second):
			case <-r.Context().Done(): // client đã bỏ cuộc, thoát để srv.Close không phải chờ
			}
		}))
		defer srv.Close()

		start := time.Now()
		err := Health(t.Context(), NewClient(), srv.URL)
		elapsed := time.Since(start)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("lỗi = %v, muốn context.DeadlineExceeded", err)
		}
		if elapsed < 1900*time.Millisecond || elapsed > 2700*time.Millisecond {
			t.Errorf("mất %v, muốn khoảng 2 giây", elapsed)
		}
	})
	t.Run("server khoẻ", func(t *testing.T) {
		srv := httptest.NewServer(newTestAPI(store.NewMemoryStore()).Routes())
		defer srv.Close()
		if err := Health(t.Context(), NewClient(), srv.URL+"/health"); err != nil {
			t.Errorf("Health = %v, muốn nil", err)
		}
	})
	t.Run("mã khác 200 là lỗi", func(t *testing.T) {
		srv := httptest.NewServer(http.NotFoundHandler())
		defer srv.Close()
		if err := Health(t.Context(), NewClient(), srv.URL); err == nil || !strings.Contains(err.Error(), "404 Not Found") {
			t.Errorf("lỗi = %v, muốn chứa 404 Not Found", err)
		}
	})
}
