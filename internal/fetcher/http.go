package fetcher

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// HTTPFetcher implementa Fetcher usando o protocolo HTTP padrão.
type HTTPFetcher struct {
}

// Fetch implementa o método Fetch da interface Fetcher para HTTPFetcher.
// Realiza uma requisição HTTP GET para a URL fornecida e retorna seu corpo.
// Retorna um erro se a requisição falhar ou o código de status não for 200.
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
