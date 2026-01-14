package fetcher

import (
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// HTTPFetcher implementa Fetcher usando o protocolo HTTP padrão.
type HTTPFetcher struct {
	Timeout time.Duration
}

// Fetch implementa o método Fetch da interface Fetcher para HTTPFetcher.
// Realiza uma requisição HTTP GET para a URL fornecida e retorna seu corpo.
// Retorna um erro se a requisição falhar ou o código de status não for 200.
func (f *HTTPFetcher) Fetch(url *url.URL) (*http.Response, error) {
	if url.Scheme == "" {
		url.Scheme = "https"
	}

	client := &http.Client{}
	if f.Timeout > 0 {
		client.Timeout = f.Timeout
	}

	res, err := client.Get(url.String())
	if err != nil {
		return nil, err
	}

	if res.StatusCode != 200 {
		res.Body.Close()
		return nil, fmt.Errorf("status code error: %d %s", res.StatusCode, res.Status)
	}

	return res, nil
}

func NewHTTPFetcherWithTimeout(timeout time.Duration) *HTTPFetcher {
	return &HTTPFetcher{
		Timeout: timeout,
	}
}

func NewHTTPFetcher() *HTTPFetcher {
	return &HTTPFetcher{
		Timeout: 0,
	}
}
