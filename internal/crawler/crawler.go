package crawler

import (
	"fmt"
	"golinko/internal/extractor"
	"golinko/internal/fetcher"
	"golinko/internal/filter"
	"golinko/internal/storage"
	"net/url"
	"sync"
)

// Config contém as configurações para o Crawler.
type Config struct {
	URL        *url.URL // URL inicial para o rastreamento.
	Depth      int      // Profundidade máxima do rastreamento.
	NumWorkers int      // Número de goroutines de trabalho.
}

// Crawler é a estrutura principal que gerencia o processo de rastreamento de URLs.
type Crawler struct {
	Config     Config          // Configurações do rastreamento.
	fetcher    fetcher.Fetcher // Componente para buscar conteúdo de URLs.
	storer     storage.Storer  // Componente para armazenar dados do rastreamento.
	filter     filter.Filter   // Componente para filtrar URLs antes do processamento.
	visited    *VisitedTracker // Mapa de URLs visitadas.
	numWorkers int
}

// Option é uma função que configura um Crawler.
// Este é o tipo usado no padrão Functional Options para o construtor New.
type Option func(*Crawler)

// crawlJob define uma tarefa de crawl.
type crawlJob struct {
	URL   *url.URL // URL a ser visitada.
	Depth int      // Profundidade atual na hierarquia de URLs.
}

// crawlResult define o resultado de uma tarefa de crawl.
type crawlResult struct {
	parent *url.URL   // A URL original que continha os links.
	links  []*url.URL // Os links encontrados na URL.
	depth  int        // A profundidade do parent.
}

type VisitedTracker struct {
	visited map[string]bool
	mu      *sync.Mutex
}

// New cria e inicializa uma nova instância de Crawler.
// Ele recebe as configurações obrigatórias (config e storer)
// e aceita uma série de funções Option para configurações opcionais
// como fetcher e filter.
func New(config Config, options ...Option) *Crawler {
	const defaultWorkers = 5

	numWorkers := config.NumWorkers
	if numWorkers <= 0 {
		numWorkers = defaultWorkers
	}

	cr := &Crawler{
		Config:     config,
		storer:     &storage.InMemoryGraphStore{},
		fetcher:    &fetcher.HTTPFetcher{},
		filter:     &filter.NullFilter{},
		visited:    &VisitedTracker{visited: make(map[string]bool), mu: &sync.Mutex{}},
		numWorkers: numWorkers,
	}

	for _, option := range options {
		option(cr)
	}

	return cr
}

// Crawl inicia o processo de rastreamento a partir da URL e profundidade configuradas.
// Ele enfileira URLs, as visita, extrai links e os armazena, respeitando a profundidade
// e filtrando links conforme o Filter configurado.
func (c *Crawler) Crawl() error {
	jobs := make(chan crawlJob, 100)
	results := make(chan crawlResult, 100)

	for i := 0; i < c.numWorkers; i++ {
		go c.worker(jobs, results)
	}

	queue := []crawlJob{{URL: c.Config.URL, Depth: 0}}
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

			if result.links == nil || result.depth >= c.Config.Depth {
				continue
			}

			for _, link := range result.links {
				if !c.filter.Allow(link) {
					continue
				}

				c.storer.StoreLink(result.parent, link)

				if !c.visited.Has(link.String()) {
					c.visited.Add(link.String())
					queue = append(queue, crawlJob{URL: link, Depth: result.depth + 1})
				}
			}
		}
	}

	close(jobs)

	return nil
}

// worker processa as tarefas de crawlJob e envia os resultados para o canal results.
func (c *Crawler) worker(jobs <-chan crawlJob, results chan<- crawlResult) {
	for job := range jobs {
		fmt.Printf("Crawling: %s (Depth: %d)\n", job.URL.String(), job.Depth)

		body, err := c.fetcher.Fetch(job.URL)
		if err != nil {
			fmt.Printf("Failed to fetch %s: %v\n", job.URL.String(), err.Error())
			c.storer.StorePage(job.URL, "FetchFailed")
			results <- crawlResult{parent: job.URL, links: nil, depth: job.Depth}
			continue
		}
		defer body.Close()

		c.storer.StorePage(job.URL, "Crawled")

		doc, err := extractor.NewExtractor(body, job.URL)
		if err != nil {
			fmt.Printf("Failed to create extractor for %s: %v\n", job.URL.String(), err.Error())
			continue
		}

		allLinks := doc.Extract()

		results <- crawlResult{
			parent: job.URL,
			links:  allLinks,
			depth:  job.Depth,
		}
	}
}

// VisitedTracker verifica se uma URL foi visitada e armazena as URLs visitadas em um mapa.
func (v *VisitedTracker) Has(url string) bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.visited[url]
}

// Add adiciona uma URL ao conjunto de URLs visitadas.
func (v *VisitedTracker) Add(url string) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.visited[url] = true
}

// WithStorer é uma Option para New que define o Storer a ser usado pelo Crawler.
// Se nenhum storer for fornecido via WithStorer, o Crawler usará um InMemoryGraphStore por padrão.
func WithStorer(storer storage.Storer) Option {
	return func(cr *Crawler) {
		if storer != nil {
			cr.storer = storer
		}
	}
}

// WithFetcher é uma Option para New que define o Fetcher a ser usado pelo Crawler.
// Se nenhum fetcher for fornecido via WithFetcher, o Crawler usará um HTTPFetcher por padrão.
func WithFetcher(fetcher fetcher.Fetcher) Option {
	return func(cr *Crawler) {
		if fetcher != nil {
			cr.fetcher = fetcher
		}
	}
}

// WithFilter é uma Option para New que define o Filter a ser usado pelo Crawler.
// Se nenhum filtro for fornecido via WithFilter, o Crawler usará um NullFilter por padrão.
func WithFilter(filter filter.Filter) Option {
	return func(cr *Crawler) {
		if filter != nil {
			cr.filter = filter
		}
	}
}
