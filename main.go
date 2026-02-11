package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/PuerkitoBio/goquery" // Our HTML parser
)

// PageData holds the logic results
type PageData struct {
	Title string
	Links []string
}

// ScrapeLogic is the brain of the operation
func ScrapeLogic(url string) (*PageData, error) {
	// 1. Fetch the website
	res, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode != 200 {
		return nil, fmt.Errorf("status code error: %d %s", res.StatusCode, res.Status)
	}

	// 2. Load the HTML document
	doc, err := goquery.NewDocumentFromReader(res.Body)
	if err != nil {
		return nil, err
	}

	// 3. Extract the Title
	title := doc.Find("title").Text()

	// 4. Extract all Links
	var links []string
	doc.Find("a").Each(func(i int, s *goquery.Selection) {
		link, exists := s.Attr("href")
		// Logic: only keep links that look like web addresses
		if exists && strings.HasPrefix(link, "http") {
			links = append(links, link)
		}
	})

	return &PageData{Title: title, Links: links}, nil
}

func main() {
	targetURL := "https://www.sewakgautam.com.np"

	fmt.Printf("🔍 Scraping Logic started for: %s\n", targetURL)

	data, err := ScrapeLogic(targetURL)
	if err != nil {
		log.Fatal(err)
	}

	// Output the results
	fmt.Printf("\n📄 Page Title: %s\n", data.Title)
	fmt.Printf("🔗 Found %d valid external links:\n", len(data.Links))

	for i, link := range data.Links {
		fmt.Printf("[%d] %s\n", i+1, link)
	}
}