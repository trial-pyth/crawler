package main

import (
	"fmt"
	"log"
	"net/url"
	"os"
	"strconv"
	"sync"
)

func main() {
	args := os.Args[1:]
	if len(args) != 3 {
		log.Fatal("usage: crawler URL maxConcurrency maxPages")
	}

	baseURL, err := url.Parse(args[0])
	if err != nil {
		log.Fatal(err)
	}

	maxConcurrency, err := strconv.Atoi(args[1])
	if err != nil || maxConcurrency < 1 {
		log.Fatal("maxConcurrency must be a positive integer")
	}

	maxPages, err := strconv.Atoi(args[2])
	if err != nil || maxPages < 1 {
		log.Fatal("maxPages must be a positive integer")
	}

	cfg := &config{
		pages:              make(map[string]PageData),
		baseURL:            baseURL,
		mu:                 &sync.Mutex{},
		wg:                 &sync.WaitGroup{},
		concurrencyControl: make(chan struct{}, maxConcurrency),
		maxPages:           maxPages,
	}

	cfg.wg.Add(1)
	go func() {
		cfg.concurrencyControl <- struct{}{}
		cfg.crawlPage(baseURL.String())
	}()

	cfg.wg.Wait()
	cfg.mu.Lock()
	defer cfg.mu.Unlock()

	for url, page := range cfg.pages {
		fmt.Println("Found page:", url)
		_ = page // (page data exists; printing URL is enough for the test)
	}

	err = writeCSVReport(cfg.pages, "report.csv")
	if err != nil {
		log.Fatal(err)
	}

}
