package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/vbauerster/mpb/v8"
	"github.com/vbauerster/mpb/v8/decor"
)

type Result struct {
	URL   string   `json:"url"`
	Links []string `json:"links"`
}

// Global slice to store results and a mutex to keep it thread-safe
var allResults []Result
var mu sync.Mutex

func crawl(targetURL string, wg *sync.WaitGroup, bar *mpb.Bar) {
	defer wg.Done()

	// 1. Stealth Setup
	client := &http.Client{Timeout: 10 * time.Second}
	req, _ := http.NewRequest("GET", targetURL, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) Chrome/121.0.0.0")

	// 2. Fetch the page
	resp, err := client.Do(req)
	if err != nil {
		bar.Increment()
		return
	}
	defer resp.Body.Close()

	// 3. Extract Links Logic
	doc, _ := goquery.NewDocumentFromReader(resp.Body)
	var foundLinks []string
	doc.Find("a").Each(func(i int, s *goquery.Selection) {
		link, _ := s.Attr("href")
		if link != "" {
			foundLinks = append(foundLinks, link)
		}
	})

	// 4. Thread-safe Save Logic
	mu.Lock()
	allResults = append(allResults, Result{URL: targetURL, Links: foundLinks})
	mu.Unlock()

	bar.Increment()
}

func main() {
	urls := []string{
		"https://google.com", "https://bing.com", "https://yahoo.com",
		"https://example.com", "https://news.ycombinator.com",
	}

	var wg sync.WaitGroup
	p := mpb.New(mpb.WithWaitGroup(&wg))

	bar := p.AddBar(int64(len(urls)),
		mpb.PrependDecorators(
			decor.Name("Scraping: ", decor.WCSyncSpaceR),
			decor.Percentage(decor.WCSyncSpace),
		),
		mpb.AppendDecorators(
			decor.OnComplete(decor.Spinner(nil), "✅ DONE"),
		),
	)

	// Launch Workers
	for _, u := range urls {
		wg.Add(1)
		go crawl(u, &wg, bar)
	}

	p.Wait()

	// Finally, save all collected data to JSON
	fileData, _ := json.MarshalIndent(allResults, "", "  ")
	_ = os.WriteFile("links.json", fileData, 0644)

	fmt.Println("\n🏁 Finished! Check 'links.json' for your data.")
}