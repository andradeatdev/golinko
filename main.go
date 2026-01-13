package main

import (
	"fmt"
	"golinko/internal/crawler"
	"golinko/internal/fetcher"
	"golinko/internal/filter"
	"golinko/internal/storage"
	"log"
	"net/url"
	"os"
	"time"
)

func main() {
	start := time.Now()

	crawlerConfig := crawler.Config{
		Depth:      1,
		NumWorkers: 5,
		URL: &url.URL{
			Scheme: "https",
			Host:   "gobyexample.com",
			Path:   "/",
		},
	}
	httpFetcher := &fetcher.HTTPFetcher{}
	graphStorer := storage.NewInMemoryGraphStore()
	// hostFilter := &filter.NullFilter{}
	hostFilter := filter.NewHostFilter("gobyexample.com")

	cr := crawler.New(crawlerConfig,
		crawler.WithStorer(graphStorer),
		crawler.WithFetcher(httpFetcher),
		crawler.WithFilter(hostFilter),
	)

	if err := cr.Crawl(); err != nil {
		log.Fatal(err)
	}

	finalGraph := graphStorer.GetGraph()

	jsonData, err := finalGraph.ToJSON()
	if err != nil {
		log.Fatal(err)
	}

	file, err := os.Create("graph.json")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	_, err = file.Write(jsonData)
	if err != nil {
		log.Fatal(err)
	}

	elapsed := time.Since(start)
	fmt.Printf("Crawling took %v", elapsed)
}
