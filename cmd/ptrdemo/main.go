// Command ptrdemo minh hoạ escape analysis, nil pointer và new(expr) của Go 1.26+.
//
//	go run ./cmd/ptrdemo       # in 20000
//	go run ./cmd/ptrdemo nil   # panic: nil pointer dereference
package main

import (
	"fmt"
	"os"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

func newCounter() *int {
	n := 0
	return &n
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "nil" {
		var p *int
		fmt.Println(*p)
		return
	}

	c := newCounter()
	*c++

	fee := new(catalog.LateFee(3))
	*fee += 5_000
	fmt.Println(*fee)
}
