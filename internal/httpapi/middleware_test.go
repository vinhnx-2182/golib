package httpapi

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/vinhnx-2182/golib/internal/store"
)

func TestChainOrder(t *testing.T) {
	var got []string
	mark := func(name string) Middleware {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				got = append(got, name)
				next.ServeHTTP(w, r)
			})
		}
	}
	h := Chain(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { got = append(got, "handler") }), mark("a"), mark("b"))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
	if s := strings.Join(got, " "); s != "a b handler" {
		t.Errorf("thứ tự = %q, muốn \"a b handler\"", s)
	}
}

func TestLoggingRecoverer(t *testing.T) {
	cases := []struct {
		name, path string
		status     int
		body       string
		logs       []string // mỗi phần tử là regexp khớp một dòng log, theo thứ tự
	}{
		{"request thường", "/health", 200, `{"status":"ok"}`,
			[]string{`level=INFO msg=request method=GET path=/health status=200 duration=\S+$`}},
		{"route lạ", "/authors", 404, "404 page not found",
			[]string{`level=INFO msg=request method=GET path=/authors status=404 duration=\S+$`}},
		{"panic", "/debug/panic", 500, `{"error":"internal error"}`,
			[]string{`level=ERROR msg=panic value=boom$`,
				`level=INFO msg=request method=GET path=/debug/panic status=500 duration=\S+$`}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var buf bytes.Buffer
			a := New(store.NewMemoryStore(), slog.New(slog.NewTextHandler(&buf, nil)), nil)
			rec := do(NewHandler(a, nil), "GET", c.path, "", "")
			if got := strings.TrimSpace(rec.Body.String()); rec.Code != c.status || got != c.body {
				t.Errorf("trả %d %s, muốn %d %s", rec.Code, got, c.status, c.body)
			}
			lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
			if len(lines) != len(c.logs) {
				t.Fatalf("có %d dòng log, muốn %d:\n%s", len(lines), len(c.logs), buf.String())
			}
			for i, re := range c.logs {
				if !regexp.MustCompile(re).MatchString(lines[i]) {
					t.Errorf("log %d = %s\nmuốn khớp %s", i, lines[i], re)
				}
			}
		})
	}
}

func TestRecovererAbort(t *testing.T) {
	defer func() {
		if v := recover(); v != http.ErrAbortHandler {
			t.Errorf("recover = %v, muốn http.ErrAbortHandler", v)
		}
	}()
	h := newTestAPI(store.NewMemoryStore()).recoverer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic(http.ErrAbortHandler)
	}))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
}

func TestStatusRecorderUnwrap(t *testing.T) {
	rec := httptest.NewRecorder()
	if err := http.NewResponseController(&statusRecorder{ResponseWriter: rec}).Flush(); err != nil || !rec.Flushed {
		t.Errorf("Flush = %v, Flushed = %v; muốn nil, true", err, rec.Flushed)
	}
}
