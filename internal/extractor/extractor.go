package extractor

import (
	"fmt"
	"io"
	"net/url"

	"golang.org/x/net/html"
)

// Extractor armazena o documento HTML parseado e a URL base para resolver os links.
type Extractor struct {
	doc     *html.Node // Documento HTML parseado
	baseURL *url.URL   // URL base para resolver os links
}

// NewExtractor cria uma nova instância de Extractor.
// Ele analisa o corpo HTML fornecido e armazena o documento junto com a URL base.
// Retorna um erro se a análise do HTML falhar.
func NewExtractor(body io.Reader, baseURL *url.URL) (*Extractor, error) {
	doc, err := html.Parse(body)
	if err != nil {
		return nil, fmt.Errorf("failed to parse html: %w", err)
	}

	return &Extractor{
		doc:     doc,
		baseURL: baseURL,
	}, nil
}

// Extract percorre o documento HTML e extrai todos os links únicos,
// resolvendo-os contra a URL base. URLs inválidas encontradas no documento
// são ignoradas silenciosamente.
func (e *Extractor) Extract() []*url.URL {
	var links []*url.URL
	e.walk(&links, e.doc)

	return links
}

// walk percorre recursivamente a árvore de nós HTML para encontrar tags <a>
// e extrai seus atributos "href", resolvendo-os para URLs absolutas.
// Ele anexa URLs válidas e resolvidas ao slice de links fornecido.
func (e *Extractor) walk(links *[]*url.URL, n *html.Node) {
	if n.Type == html.ElementNode && n.Data == "a" {
		for _, a := range n.Attr {
			if a.Key == "href" {
				u, err := url.Parse(a.Val)
				if err != nil {
					continue
				}

				resolvedURL := e.baseURL.ResolveReference(u)
				resolvedURL.Fragment = ""

				*links = append(*links, resolvedURL)
			}
		}
	}

	for c := n.FirstChild; c != nil; c = c.NextSibling {
		e.walk(links, c)
	}
}
