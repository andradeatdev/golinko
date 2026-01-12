package extractor

import (
	"fmt"
	"net/url"
	"strings"

	"golang.org/x/net/html"
)

type Document struct {
	URL  *url.URL
	HTML string
	Doc  *html.Node
}

type FilterURL struct {
	IncludeHost string
	MatchPath   string
}

func New(url *url.URL, html string) *Document {
	return &Document{
		URL:  url,
		HTML: html,
	}
}

func (e *Document) Extract() ([]*url.URL, error) {
	body := strings.NewReader(e.HTML)
	doc, err := html.Parse(body)
	if err != nil {
		return nil, fmt.Errorf("failed to parse html: %w", err)
	}

	var links []*url.URL
	walk(doc, e.URL, &links)

	return links, nil
}

func walk(n *html.Node, baseURL *url.URL, links *[]*url.URL) {
	if n.Type == html.ElementNode && n.Data == "a" {
		for _, a := range n.Attr {
			if a.Key == "href" {
				u, err := url.Parse(a.Val)
				if err != nil {
					fmt.Printf("skipping invalid url: %s\n", a.Val)
					continue
				}

				u = baseURL.ResolveReference(u)
				u.Fragment = ""

				*links = append(*links, u)
			}
		}
	}

	for c := n.FirstChild; c != nil; c = c.NextSibling {
		walk(c, baseURL, links)
	}
}
