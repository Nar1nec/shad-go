//go:build !solution

package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

func main() {
	for _, arg := range os.Args[1:]{
		if resp, err := http.Get(string(arg)); err != nil {
			os.Exit(1)
		} else {
			defer resp.Body.Close()

			if body, err := io.ReadAll(resp.Body); err != nil {
				os.Exit(1)
			} else {
				fmt.Printf("Body: %s\n", string(body))
			}
		}
	}
}
