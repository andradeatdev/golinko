package crawler

import (
	"fmt"
	"golinko/internal/extractor"
	"io"

	"net/http"
	"net/url"
)

type Config struct {
	URL   *url.URL
	Depth int
}

type Crawler struct {
	Config  Config
	fetcher Fetcher
	storer  Storer
	queue   []crawlJob
	visited map[string]bool
}

// Storer define a absração para armazenar informações sobre o crawl.
type Storer interface {
	// StorePage armazena informações sobre uma página visitada.
	StorePage(pageURL *url.URL, status string) error

	// StoreLink armazena que uma página de origem linka para uma página de destino.
	StoreLink(sourceURL *url.URL, targetURL *url.URL) error
}

type crawlJob struct {
	URL   *url.URL
	Depth int
}

type Fetcher interface {
	Fetch(url *url.URL) (io.ReadCloser, error)
}

// HTTPFetcher implementa Fetcher usando o protocolo HTTP.
type HTTPFetcher struct {
}

func New(config Config, fetcher Fetcher, storer Storer) *Crawler {
	return &Crawler{
		Config:  config,
		fetcher: fetcher,
		storer:  storer,
		visited: make(map[string]bool),
	}
}

func (f *HTTPFetcher) Fetch(url *url.URL) (io.ReadCloser, error) {
	res, err := http.Get(url.String())
	if err != nil {
		return nil, err
	}

	if res.StatusCode != 200 {
		res.Body.Close()
		return nil, fmt.Errorf("status code error: %d %s", res.StatusCode, res.Status)
	}

	return res.Body, nil
}

func (c *Crawler) Crawl() error {
	c.queue = append(c.queue, crawlJob{
		URL:   c.Config.URL,
		Depth: 0,
	})

	for len(c.queue) > 0 {
		currentJob := c.queue[0]

		if currentJob.Depth > c.Config.Depth {
			continue
		}

		currentURL := currentJob.URL
		c.queue = c.queue[1:]

		if c.visited[currentURL.String()] {
			continue
		}

		c.visited[currentURL.String()] = true
		fmt.Printf("Crawling: %s (Depth: %d)\n", currentURL.String(), currentJob.Depth)

		body, err := c.fetcher.Fetch(currentURL)
		if err != nil {
			fmt.Printf("Failed to fetch %s: %v\n", currentURL.String(), err.Error())
			c.storer.StorePage(currentURL, "FetchFailed")
			continue
		}
		defer body.Close()

		c.storer.StorePage(currentURL, "Crawled")

		htmlBody, err := io.ReadAll(body)
		if err != nil {
			fmt.Printf("Failed to read body of %s: %v\n", currentURL.String(), err.Error())
			continue
		}

		doc := extractor.New(currentURL, string(htmlBody))
		allLinks, err := doc.Extract()
		if err != nil {
			fmt.Printf("Failed to extract links from %s: %v\n", currentURL.String(), err.Error())
			continue
		}

		filteredLinks := filterLinks(allLinks, c.Config.URL.Host)

		for _, link := range filteredLinks {
			c.storer.StoreLink(currentURL, link)

			if !c.visited[link.String()] {
				c.queue = append(c.queue, crawlJob{URL: link, Depth: currentJob.Depth + 1})
			}
		}
	}

	return nil
}

func filterLinks(links []*url.URL, includeHost string) []*url.URL {
	var filteredLinks []*url.URL

	for _, link := range links {
		if link.Host == includeHost {
			filteredLinks = append(filteredLinks, link)
		}
	}

	return filteredLinks
}
