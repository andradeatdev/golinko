package extractor

import (
	"fmt"
	"golinko/internal/filter"
	"io"
	"net/url"

	"golang.org/x/net/html"
)

type Extractor struct {
	doc     *html.Node
	baseURL *url.URL
	filter  filter.Filter
}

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

func (e *Extractor) Extract(filter filter.Filter) []*url.URL {
	var links []*url.URL
	e.filter = filter
	e.walk(&links, e.doc)

	return links
}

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

				if e.filter != nil && !e.filter.Allow(resolvedURL) {
					continue
				}

				*links = append(*links, resolvedURL)
			}
		}
	}

	for c := n.FirstChild; c != nil; c = c.NextSibling {
		e.walk(links, c)
	}
}
