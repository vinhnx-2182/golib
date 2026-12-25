package httpapi

import (
	"context"
	"crypto/subtle"
	"net/http"
	"time"
)

// Middleware bọc một handler để thêm việc trước hoặc sau nó.
type Middleware func(http.Handler) http.Handler

// Chain bọc h bằng các middleware; cái đứng đầu nằm ngoài cùng, nhận request trước tiên.
func Chain(h http.Handler, mws ...Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

// statusRecorder ghi lại mã status mà handler trả, vì http.ResponseWriter không cho đọc lại.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

// Unwrap để http.ResponseController tới được writer gốc (Flush, SetWriteDeadline...).
func (r *statusRecorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

// logging ghi một dòng log cho mỗi request đã xử lý xong.
func (a *API) logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		// Handler không gọi WriteHeader thì net/http trả 200.
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		a.Log.Info("request", "method", r.Method, "path", r.URL.Path,
			"status", rec.status, "duration", time.Since(start))
	})
}

// recoverer biến panic của handler thành 500. Phải nằm trong logging để dòng log có status=500.
func (a *API) recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			v := recover()
			if v == nil {
				return
			}
			if v == http.ErrAbortHandler {
				panic(v) // handler chủ động cắt kết nối, để net/http xử lý
			}
			a.Log.Error("panic", "value", v)
			writeErrorJSON(w, http.StatusInternalServerError, "internal error")
		}()
		next.ServeHTTP(w, r)
	})
}

// ctxKey là kiểu riêng của package nên khoá context không đụng khoá của package khác.
type ctxKey int

const memberIDKey ctxKey = iota

// MemberID trả ID bạn đọc mà requireKey đã gắn vào ctx; ok == false khi request chưa xác thực.
func MemberID(ctx context.Context) (id int, ok bool) {
	id, ok = ctx.Value(memberIDKey).(int)
	return id, ok
}

// requireKey chỉ cho qua request có header X-API-Key hợp lệ và gắn ID bạn đọc vào context; còn lại trả 401.
func (a *API) requireKey(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := []byte(r.Header.Get("X-API-Key"))
		memberID, ok := 0, false
		// So với mọi key, không dừng sớm và không tra map, để thời gian xử lý không gợi ý key nào gần đúng.
		for key, id := range a.keys {
			if subtle.ConstantTimeCompare(got, []byte(key)) == 1 {
				memberID, ok = id, true
			}
		}
		if !ok {
			writeErrorJSON(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), memberIDKey, memberID)))
	})
}
