package fetcher

import (
	"io"
	"net/url"
)

// Fetcher define a abstração para buscar o conteúdo de uma URL.
type Fetcher interface {
	// Fetch busca o conteúdo da URL fornecida e retorna um io.ReadCloser
	// para ler o corpo da resposta.
	Fetch(url *url.URL) (io.ReadCloser, error)
}
