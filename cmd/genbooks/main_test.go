package main

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

func TestWriteBooks(t *testing.T) {
	for _, n := range []int{0, 1, 1000} {
		var buf bytes.Buffer
		if err := writeBooks(&buf, n); err != nil {
			t.Fatal(err)
		}
		var books []catalog.Book
		if err := json.Unmarshal(buf.Bytes(), &books); err != nil {
			t.Fatalf("n = %d: %v", n, err)
		}
		seen := make(map[string]bool)
		for _, b := range books {
			if err := b.Validate(); err != nil {
				t.Errorf("sách %s: %v", b.ISBN, err)
			}
			seen[b.ISBN] = true
		}
		if len(books) != n || len(seen) != n {
			t.Errorf("n = %d: có %d sách, %d ISBN khác nhau", n, len(books), len(seen))
		}
	}
}
