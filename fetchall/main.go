//go:build !solution

package main

import (
	"os"
	"strings"
	"net/http"
	"sync"
)

func sendRequest(url string, wg *sync.WaitGroup) {
	defer wg.Done()
	if strings.HasPrefix(url, "http") || strings.HasPrefix(url, "https"){
		http.Get(url);
	}
}

func main() {
	
	var wg sync.WaitGroup

	for _, url := range os.Args[1:]{
		wg.Add(1)
		go sendRequest(string(url), &wg)
	}

	wg.Wait()
}
