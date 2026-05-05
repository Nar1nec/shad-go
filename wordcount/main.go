//go:build !solution

package main

import (
	"fmt"
	"os"
    "strings"
)

func main() {
    wordCount := make(map[string]int)
    for _, value := range os.Args[1:] {
        if data, err := os.ReadFile(value); err != nil{
            panic(err)
        } else {
            lines := strings.Split(string(data), "\n")
            for _, line := range lines{
                wordCount[line] += 1
            }
        }
    }
    
    for char, count := range wordCount {
        if count > 1{
            fmt.Printf("%d\t%s\n", count, char)
        }
    }
}
