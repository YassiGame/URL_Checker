package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"sync"
	"time"
)

// setup worker
var wg sync.WaitGroup

// function to check url
type Result struct {
	Link          string
	OK            bool
	StatusCode    int
	ContentLength int64
	Err           error
}

func checkURL(client *http.Client, url string) Result {
	resp, err := client.Get(url)

	var result Result

	if err != nil {
		result = Result{Link: url, OK: false, Err: err}
	} else {
		result = Result{
			Link:          url,
			OK:            true,
			Err:           nil,
			StatusCode:    resp.StatusCode,
			ContentLength: resp.ContentLength,
		}
	}

	return result
}

func main() {
	// setup flags
	file_name := flag.String("f", "", "fichier contenant les URLs")
	concurrency := flag.Int("c", 10, "nombre de workers")
	timeout := flag.Duration("timeout", 3*time.Second, "timeout par requête (ex: 2s, 500ms)")

	flag.Parse()

	// checking if flags
	if *file_name == "" {
		fmt.Println("The flag -f file is required")
		os.Exit(1)
	}
	if *concurrency <= 0 {
		fmt.Println("The flag -c concurrency must be a positive integer")
		os.Exit(1)
	}

	// create an http client
	client := &http.Client{Timeout: *timeout}

	// setup results channel
	results := make(chan Result)

	// get the data of the file
	file, err := os.ReadFile(*file_name)
	if err != nil {
		return
	}

	// get all the links in the txt file
	var linkRe = regexp.MustCompile(`(?i)\b(?:https?://|www\.)[^\s<>()]+|\b(?:[a-z0-9-]+\.)+[a-z]{2,}(?:/[^\s<>()]*)?`)
	links := linkRe.FindAllString(string(file), -1)

	// checking for every link
	sem := make(chan struct{}, *concurrency) // limit of workers

	go func() {
		for _, link := range links {
			wg.Add(1)
			sem <- struct{}{}

			go func(link string) {
				defer wg.Done()
				defer func() { <-sem }()

				fmt.Println("🧩 Checking:", link)
				results <- checkURL(client, link)
			}(link)
		}

		wg.Wait()
		close(results)
	}()

	// printing the results
	errors, success := 0, 0

	for result := range results {
		if result.Err != nil {
			errors += 1
			fmt.Printf("🔥 Error with link: %s\n > %v\n", result.Link, result.Err)
		} else {
			success += 1
		}
	}

	fmt.Printf("\n📦 %d success found, %d errors found\n", success, errors)

}
