package crawler

import (
	"fmt"
	"golinko/internal/extractor"
	"golinko/internal/fetcher"
	"golinko/internal/filter"
	"golinko/internal/storage"
	"golinko/internal/tracker"
	"net/url"
)

type Config struct {
	URL        *url.URL
	Depth      int
	NumWorkers int
	MaxTries   int
}

type Crawler struct {
	Config     *Config
	fetcher    fetcher.Fetcher
	storer     storage.Storer
	filter     filter.Filter
	visited    tracker.VisitedTracker
	numWorkers int
}

type Option func(*Crawler)

type crawlJob struct {
	URL   *url.URL
	Depth int
	Tries int
}

type crawlResult struct {
	// parent *url.URL
	// depth int
	job   crawlJob
	links []*url.URL
	err   error
}

func New(config *Config, options ...Option) *Crawler {
	const defaultWorkers = 5

	numWorkers := config.NumWorkers
	if numWorkers <= 0 {
		numWorkers = defaultWorkers
	}

	cr := &Crawler{
		Config:     config,
		storer:     storage.NewInMemoryGraphStore(),
		fetcher:    fetcher.NewHTTPFetcher(),
		filter:     filter.NewNullFilter(),
		visited:    tracker.NewVisitedTracker(),
		numWorkers: numWorkers,
	}

	for _, option := range options {
		option(cr)
	}

	return cr
}

func NewDefaultConfig() *Config {
	return &Config{
		URL: &url.URL{
			Scheme: "https",
			Host:   "gobyexample.com",
			Path:   "/",
		},
		Depth:      1,
		NumWorkers: 5,
	}

}

func (c *Crawler) Crawl() error {
	jobs := make(chan crawlJob, 100)
	results := make(chan crawlResult, 100)

	for i := 0; i < c.numWorkers; i++ {
		go c.worker(jobs, results)
	}

	queue := []crawlJob{{
		URL:   c.Config.URL,
		Depth: 0,
		Tries: 0,
	}}
	c.visited.Add(c.Config.URL.String())

	activeJobs := 0
	for len(queue) > 0 || activeJobs > 0 {
		var jobToSend crawlJob
		var jobsChan chan<- crawlJob

		if len(queue) > 0 {
			jobToSend = queue[0]
			jobsChan = jobs
		}

		select {
		case jobsChan <- jobToSend:
			queue = queue[1:]
			activeJobs++

		case result := <-results:
			activeJobs--

			if result.err != nil {
				job := result.job
				job.Tries++

				if job.Tries < c.Config.MaxTries {
					fmt.Printf("Retrying: %s (Depth: %d)\n", job.URL.String(), job.Depth)
					queue = append(queue, job)
				} else {
					c.storer.StorePage(result.job.URL, "FetchFailed")
				}
				continue
			}

			if result.job.Depth >= c.Config.Depth {
				continue
			}

			for _, link := range result.links {
				c.storer.StoreLink(result.job.URL, link)

				if c.visited.Add(link.String()) {
					queue = append(queue, crawlJob{URL: link, Depth: result.job.Depth + 1, Tries: 0})
				}
			}
		}
	}

	close(jobs)
	return nil
}

func (c *Crawler) worker(jobs <-chan crawlJob, results chan<- crawlResult) {
	for job := range jobs {
		fmt.Printf("Crawling: %s (Depth: %d)\n", job.URL.String(), job.Depth)

		res, err := c.fetcher.Fetch(job.URL)
		if err != nil {
			fmt.Printf("Failed to fetch %s: %v\n", job.URL.String(), err.Error())
			c.storer.StorePage(job.URL, "FetchFailed")
			results <- crawlResult{job: job, err: err}
			continue
		}
		defer res.Body.Close()

		c.storer.StorePage(job.URL, "Crawled")

		doc, err := extractor.NewExtractor(res.Body, job.URL)
		if err != nil {
			fmt.Printf("Failed to create extractor for %s: %v\n", job.URL.String(), err.Error())
			continue
		}

		allLinks := doc.Extract(c.filter)

		results <- crawlResult{
			job:   job,
			links: allLinks,
		}

	}
}

func WithStorer(storer storage.Storer) Option {
	return func(cr *Crawler) {
		if storer != nil {
			cr.storer = storer
		}
	}
}

func WithFetcher(fetcher fetcher.Fetcher) Option {
	return func(cr *Crawler) {
		if fetcher != nil {
			cr.fetcher = fetcher
		}
	}
}

func WithFilter(filter filter.Filter) Option {
	return func(cr *Crawler) {
		if filter != nil {
			cr.filter = filter
		}
	}
}
