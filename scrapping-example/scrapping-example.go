package main

import (
	"fmt"
	"strings"

	"github.com/gocolly/colly/v2"
)

func main() {
	// Go Scraping
	var elements = scrapExample("https://www.adaface.com/questions/go")
	fmt.Printf("All elements found: %v", elements)
}

func DisplayCustomMessage(message string) {
	fmt.Printf("Message: %v\n", message)
}

func scrapExample(url string) []string {

	c := colly.NewCollector()

	foundElements := []string{}

	// for each target element: "question-question"
	c.OnHTML(".public-question-results .question-question", func(h *colly.HTMLElement) {
		var txt = strings.TrimSpace(h.Text)
		foundElements = append(foundElements, txt)
		fmt.Printf("HTML élément: %v\n", txt)
	})

	c.OnRequest(func(r *colly.Request) {
		fmt.Printf("Visiting %v\n", r.URL)
	})

	c.Visit(url)

	return foundElements
}
