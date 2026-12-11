// Command closuredemo cho thấy mỗi vòng lặp for có biến i riêng (Go 1.22+).
package main

import "fmt"

func main() {
	var funcs []func() int
	for i := range 3 {
		funcs = append(funcs, func() int { return i })
	}
	for _, f := range funcs {
		fmt.Print(f(), " ")
	}
	fmt.Println()
}
