package main

import (
	"fmt"
	"log"
	"net/url"
	"sync"
)

type config struct {
	pages              map[string]PageData
	baseURL            *url.URL
	mu                 *sync.Mutex
	concurrencyControl chan struct{}
	wg                 *sync.WaitGroup
	maxPages           int
}

func (cfg *config) addPageVisit(normalizedURL string) (isFirst bool) {
	cfg.mu.Lock()
	defer cfg.mu.Unlock()

	if len(cfg.pages) >= cfg.maxPages {
		return false
	}

	if _, ok := cfg.pages[normalizedURL]; ok {
		return false
	}

	cfg.pages[normalizedURL] = PageData{
		URL: normalizedURL,
	}

	return true
}

func (cfg *config) crawlPage(rawCurrentURL string) {
	defer cfg.wg.Done()
	defer func() { <-cfg.concurrencyControl }()
	parsedCurrentURL, err := url.Parse(rawCurrentURL)
	if err != nil {
		log.Println("Error parsing current URL: ", err)
		return
	}

	if parsedCurrentURL.Host != cfg.baseURL.Host {
		return
	}

	normalizedCurrentURL, err := normalizeURL(rawCurrentURL)
	if err != nil {
		log.Println("Error normalizing current URL", err)
		return
	}

	isFirst := cfg.addPageVisit(normalizedCurrentURL)
	if !isFirst {
		return
	}

	fmt.Println("Crawling: ", rawCurrentURL)

	html, err := getHTML(rawCurrentURL)
	if err != nil {
		log.Println("Error fetching content for page: ", normalizedCurrentURL, "err: ", err)
		return
	}

	pageData := extractPageData(html, rawCurrentURL)
	cfg.mu.Lock()
	cfg.pages[normalizedCurrentURL] = pageData
	cfg.mu.Unlock()

	links, err := getURLsFromHTML(html, parsedCurrentURL)
	if err != nil {
		log.Println("Error extracting URLs for pages: ", normalizedCurrentURL, "err: ", err)
	}

	for _, link := range links {
		cfg.wg.Add(1)
		go func() {
			cfg.concurrencyControl <- struct{}{}
			cfg.crawlPage(link)
		}()
	}
}
