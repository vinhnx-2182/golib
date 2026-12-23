package main

import (
	"flag"
	"fmt"
	"io"

	"github.com/vinhnx-2182/golib/internal/apiclient"
)

// remoteList xử lý "remote-list --api <url>": in danh sách sách lấy từ server golib-api.
func remoteList(out io.Writer, args []string) error {
	flags := flag.NewFlagSet("remote-list", flag.ContinueOnError)
	api := flags.String("api", "http://localhost:8080", "địa chỉ của golib-api")
	if err := flags.Parse(args); err != nil {
		return err
	}
	books, err := apiclient.ListBooks(*api)
	if err != nil {
		return err
	}
	for _, b := range books {
		fmt.Fprintf(out, "%d. %s (%s) còn %d\n", b.ID, b.Title, b.Author, b.Available)
	}
	return nil
}
