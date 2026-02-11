package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

type ScrapeResult struct {
	URL   string   `json:"url"`
	Links []string `json:"links"`
}

func saveLinks(data ScrapeResult) {
	file, _ := json.MarshalIndent(data, "", "  ")
	_ = os.WriteFile("links.json", file, 0644)
	fmt.Println("💾 Links saved to links.json")
}

func stealthScrape(targetURL string) {
	// 1. Setup the Client and Request
	client := &http.Client{}
	req, _ := http.NewRequest("GET", targetURL, nil)

	// 2. Add the "Stealth" Header
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/121.0.0.0")

	// 3. Perform the request
	res, err := client.Do(req)
	if err != nil || res.StatusCode != 200 {
		fmt.Println("❌ Blocked or Network Error")
		return
	}
	defer res.Body.Close()

	// 4. Parse the HTML
	doc, _ := goquery.NewDocumentFromReader(res.Body)
	var foundLinks []string

	doc.Find("a").Each(func(i int, s *goquery.Selection) {
		val, _ := s.Attr("href")
		if strings.HasPrefix(val, "http") {
			foundLinks = append(foundLinks, val)
		}
	})

	// 5. Save the results
	result := ScrapeResult{
		URL:   targetURL,
		Links: foundLinks,
	}
	saveLinks(result)
}

func main() {
	url := "https://news.ycombinator.com" // A good site to test on
	fmt.Printf("🕵️ Starting stealth scrape on %s...\n", url)
	stealthScrape(url)
}