package apiclient

import (
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestListBooks(t *testing.T) {
	old := httpClient.Timeout
	httpClient.Timeout = 200 * time.Millisecond
	t.Cleanup(func() { httpClient.Timeout = old })

	cases := []struct {
		name    string
		handler http.HandlerFunc
		want    []Book
		wantErr string // rỗng nghĩa là không lỗi
	}{
		{
			name: "thành công",
			handler: func(w http.ResponseWriter, r *http.Request) {
				io.WriteString(w, `[{"id":1,"title":"Go","author":"Donovan","available":2}]`)
			},
			want: []Book{{ID: 1, Title: "Go", Author: "Donovan", Available: 2}},
		},
		{
			name:    "server trả 404",
			handler: http.NotFound,
			wantErr: "404 Not Found",
		},
		{
			name: "handler ngủ lâu hơn timeout",
			handler: func(w http.ResponseWriter, r *http.Request) {
				select {
				case <-time.After(5 * time.Second):
				case <-r.Context().Done(): // client đã bỏ cuộc, thoát để srv.Close không phải chờ
				}
			},
			wantErr: "Client.Timeout exceeded",
		},
		{
			name:    "body không phải JSON",
			handler: func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "<html>") },
			wantErr: "đọc JSON",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			srv := httptest.NewServer(c.handler)
			defer srv.Close()

			start := time.Now()
			got, err := ListBooks(srv.URL)
			if elapsed := time.Since(start); elapsed >= time.Second {
				t.Errorf("mất %v, muốn dưới 1 giây", elapsed)
			}
			if c.wantErr == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), c.wantErr) {
				t.Fatalf("lỗi = %v, muốn chứa %q", err, c.wantErr)
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("ListBooks = %v, muốn %v", got, c.want)
			}
		})
	}
}
