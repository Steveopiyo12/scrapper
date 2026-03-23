package main

import (
	"fmt"
	"log"

	"github.com/gocolly/colly/v2"
)

func main() {
	//Initialize the collector

	c := colly.NewCollector(
		colly.AllowedDomains("neuracreations.com", "www.neuracreations.com"),
	)

	//Look for all h1 tags

	c.OnHTML("h2", func(e *colly.HTMLElement) {
		fmt.Printf("Found H1: %s\n", e.Text)
	})

	//Optional: Log progress
	c.OnRequest(func(r *colly.Request) {
		fmt.Println("Visiting", r.URL.String())
	})

	//Start the scrapper
	err := c.Visit("https://neuracreations.com")
	if err != nil {
		log.Fatal(err)
	}
}
