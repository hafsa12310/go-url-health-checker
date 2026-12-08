package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"
	"os"
)

// Result holds the outcome of checking one URL.
type Result struct {
	URL      string
	Status   int
	Duration time.Duration
	Err      error
}

// checkURL checks a single URL and sends the result into the channel.
func checkURL(client *http.Client, url string, results chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()

	start := time.Now()
	resp, err := client.Get(url)
	elapsed := time.Since(start)

	if err != nil {
		results <- Result{URL: url, Duration: elapsed, Err: err}
		return
	}
	defer resp.Body.Close()
	results <- Result{URL: url, Status: resp.StatusCode, Duration: elapsed}
}

func main() {
	// urls := []string{
	// 	"https://ubuntu.com",
	// 	"https://github.com",
	// 	"https://go.dev",
	// 	"https://example.com",
	// }

	urls := os.Args[1:]
if len(urls) == 0 {
	fmt.Println("Usage: go run main.go <url1> <url2> ...")
	return
}

	client := &http.Client{Timeout: 5 * time.Second}
	results := make(chan Result, len(urls))
	var wg sync.WaitGroup

	start := time.Now()
	for _, url := range urls {
		wg.Add(1)
		go checkURL(client, url, results, &wg)
	}

	wg.Wait()
	close(results)

	for r := range results {
		if r.Err != nil {
			fmt.Printf("%-25s ERROR  %v (%v)\n", r.URL, r.Err, r.Duration)
			continue
		}
		fmt.Printf("%-25s %d    %v\n", r.URL, r.Status, r.Duration)
	}
	fmt.Println("Total time:", time.Since(start))
}