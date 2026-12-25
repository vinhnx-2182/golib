package httpapi

import (
	jsonv1 "encoding/json"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"testing"
	"time"
)

// TestV1vsV2 ghi lại các khác biệt hành vi giữa encoding/json và encoding/json/v2.
func TestV1vsV2(t *testing.T) {
	type item struct {
		Title string `json:"title"`
	}
	type list struct {
		Tags []string `json:"tags"`
	}
	type count struct {
		N int `json:"n,omitempty"`
	}
	type wait struct {
		D time.Duration `json:"d"`
	}
	// marshal kiểm tra kết quả của v1 và v2 trên cùng một giá trị.
	marshal := func(t *testing.T, v any, wantV1, wantV2 string) {
		t.Helper()
		if got, err := jsonv1.Marshal(v); err != nil || string(got) != wantV1 {
			t.Errorf("v1 = %s, %v; muốn %s", got, err, wantV1)
		}
		if got, err := json.Marshal(v); err != nil || string(got) != wantV2 {
			t.Errorf("v2 = %s, %v; muốn %s", got, err, wantV2)
		}
	}

	t.Run("khớp hoa thường", func(t *testing.T) {
		const in = `{"TITLE":"Go"}`
		var v1, v2 item
		if err := jsonv1.Unmarshal([]byte(in), &v1); err != nil || v1.Title != "Go" {
			t.Errorf("v1 = %+v, %v; muốn khớp không phân biệt hoa thường", v1, err)
		}
		if err := json.Unmarshal([]byte(in), &v2); err != nil || v2.Title != "" {
			t.Errorf("v2 = %+v, %v; muốn bỏ qua khoá TITLE", v2, err)
		}
	})
	t.Run("slice nil", func(t *testing.T) {
		marshal(t, list{}, `{"tags":null}`, `{"tags":[]}`)
	})
	t.Run("khoá trùng", func(t *testing.T) {
		const in = `{"title":"A","title":"B"}`
		var v1, v2 item
		if err := jsonv1.Unmarshal([]byte(in), &v1); err != nil || v1.Title != "B" {
			t.Errorf("v1 = %+v, %v; muốn lấy giá trị cuối", v1, err)
		}
		if err := json.Unmarshal([]byte(in), &v2); !errors.Is(err, jsontext.ErrDuplicateName) {
			t.Errorf("v2 lỗi = %v, muốn ErrDuplicateName", err)
		}
	})
	t.Run("omitempty với số 0", func(t *testing.T) {
		// v2 chỉ coi null, "", {} và [] là rỗng; muốn bỏ số 0 thì dùng omitzero.
		marshal(t, count{}, `{}`, `{"n":0}`)
	})
	t.Run("time.Duration", func(t *testing.T) {
		v := wait{90 * time.Second}
		if got, err := jsonv1.Marshal(v); err != nil || string(got) != `{"d":90000000000}` {
			t.Errorf("v1 = %s, %v; muốn số nano giây", got, err)
		}
		// v2 không chọn sẵn cách ghi Duration nên báo lỗi thay vì đoán.
		if got, err := json.Marshal(v); err == nil {
			t.Errorf("v2 = %s, muốn lỗi", got)
		} else if _, ok := errors.AsType[*json.SemanticError](err); !ok {
			t.Errorf("v2 lỗi = %v, muốn *json.SemanticError", err)
		}
	})
	t.Run("DefaultOptionsV1 giống v1", func(t *testing.T) {
		for _, v := range []any{list{}, count{}, wait{90 * time.Second}, item{"<Go> & C"}} {
			want, err := jsonv1.Marshal(v)
			if err != nil {
				t.Fatal(err)
			}
			if got, err := json.Marshal(v, jsonv1.DefaultOptionsV1()); err != nil || string(got) != string(want) {
				t.Errorf("%T: v2 với DefaultOptionsV1 = %s, %v; muốn %s", v, got, err, want)
			}
		}
	})
}
