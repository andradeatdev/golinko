package main

import (
	"golinko/internal/crawler"
	"log"
	"net/url"
	"os"
)

func main() {
	httpFetcher := &crawler.HTTPFetcher{}
	graphStorer := crawler.NewInMemoryGraphStore()

	cr := crawler.New(crawler.Config{
		Depth: 2,
		URL: &url.URL{
			Scheme: "https",
			Host:   "gobyexample.com",
			Path:   "/",
		},
	}, httpFetcher, graphStorer)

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

	// fmt.Println("\n--- Graph as JSON ---")
	// fmt.Println(string(jsonData))
	// fmt.Println("\n--- Crawl Finished ---")
	// fmt.Printf("Nodes found: %d\n", len(finalGraph.GetNodes()))
	// fmt.Printf("Edges found: %d\n", len(finalGraph.GetEdges()))
}
