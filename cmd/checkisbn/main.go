// Command checkisbn kiểm tra thử module isbn qua Go workspace.
package main

import (
	"fmt"

	"github.com/vinhnx-2182/isbn"
)

func main() {
	fmt.Println(isbn.Valid("9786041234567"), isbn.Valid("123"))
}
