package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"sync"
	"time"
)

type config struct {
	pages              map[string]PageData
	baseURL            *url.URL
	mu                 *sync.Mutex
	concurrencyControl chan struct{}
	wg                 *sync.WaitGroup
	maxPages           int
}

func main() {
	args := os.Args[1:]
	if len(args) < 1 {
		fmt.Println("no website provided")
		os.Exit(1)
	}
	if len(args) > 3 {
		fmt.Println("too many arguments provided")
		os.Exit(1)
	}
	baseURLStr := args[0]
	maxConcurrency := 5
	maxPages := 100

	if len(args) >= 2 {
		if v, err := strconv.Atoi(args[1]); err == nil && v > 0 {
			maxConcurrency = v
		} else {
			fmt.Println("invalid maxConcurrency, must be a positive integer")
			os.Exit(1)
		}
	}
	if len(args) == 3 {
		if v, err := strconv.Atoi(args[2]); err == nil && v > 0 {
			maxPages = v
		} else {
			fmt.Println("invalid maxPages, must be a positive integer")
			os.Exit(1)
		}
	}

	fmt.Printf("starting crawl of: %s (maxConcurrency=%d, maxPages=%d)\n", baseURLStr, maxConcurrency, maxPages)

	baseURL, err := url.Parse(baseURLStr)
	if err != nil {
		fmt.Printf("invalid base url: %s\n", baseURLStr)
		os.Exit(1)
	}

	cfg := &config{
		pages:              make(map[string]PageData),
		baseURL:            baseURL,
		mu:                 &sync.Mutex{},
		concurrencyControl: make(chan struct{}, maxConcurrency),
		wg:                 &sync.WaitGroup{},
		maxPages:           maxPages,
	}

	cfg.wg.Add(1)
	go cfg.crawlPage(baseURLStr)
	cfg.wg.Wait()

	err = WriteCSVReport(cfg.pages, "report.csv")
	if err != nil {
		fmt.Printf("error writing CSV report: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Crawl report written to report.csv")
}

func (cfg *config) pageCount() int {
	cfg.mu.Lock()
	defer cfg.mu.Unlock()
	return len(cfg.pages)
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
	// placeholder, will be updated after HTML fetch
	cfg.pages[normalizedURL] = PageData{}
	return true
}

func (cfg *config) crawlPage(rawCurrentURL string) {
	defer cfg.wg.Done()
	cfg.concurrencyControl <- struct{}{}
	defer func() { <-cfg.concurrencyControl }()

	currParsed, err := url.Parse(rawCurrentURL)
	if err != nil {
		fmt.Printf("invalid current url: %s\n", rawCurrentURL)
		return
	}
	if cfg.baseURL.Host != currParsed.Host {
		return
	}
	normURL, err := normalizeURL(rawCurrentURL)
	if err != nil {
		fmt.Printf("could not normalize url: %s\n", rawCurrentURL)
		return
	}
	if !cfg.addPageVisit(normURL) {
		return
	}

	fmt.Printf("Crawling: %s\n", rawCurrentURL)
	time.Sleep(2 * time.Second)
	html, err := getHTML(rawCurrentURL)
	if err != nil {
		fmt.Printf("error fetching HTML: %v\n", err)
		return
	}

	currBase, err := url.Parse(rawCurrentURL)
	if err != nil {
		return
	}
	outgoingLinks, _ := getURLsFromHTML(html, currBase)
	imageURLs, _ := getImagesFromHTML(html, currBase)
	h1 := getH1FromHTML(html)
	firstParagraph := getFirstParagraphFromHTML(html)

	pageData := PageData{
		URL:            rawCurrentURL,
		H1:             h1,
		FirstParagraph: firstParagraph,
		OutgoingLinks:  outgoingLinks,
		ImageURLs:      imageURLs,
	}
	cfg.mu.Lock()
	cfg.pages[normURL] = pageData
	cfg.mu.Unlock()

	urls := outgoingLinks
	for _, u := range urls {
		if cfg.pageCount() >= cfg.maxPages {
			break
		}
		cfg.wg.Add(1)
		go cfg.crawlPage(u)
	}
}

// getHTML fetches the HTML content of a URL, returns string and error
func getHTML(rawURL string) (string, error) {
	client := &http.Client{}
	req, err := http.NewRequest("GET", rawURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "BootCrawler/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("HTTP error: %d", resp.StatusCode)
	}
	ct := resp.Header.Get("Content-Type")
	if ct == "" || len(ct) < 9 || ct[:9] != "text/html" {
		return "", fmt.Errorf("content-type is not text/html: %s", ct)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(body), nil
}
