package crawler

import (
	"golinko/internal/graph"
	"net/url"
)

// InMemoryGraphStore é uma implementação de Storer que guarda o grafo em memória.
type InMemoryGraphStore struct {
	graph *graph.Graph
}

// NewInMemoryGraphStore cria uma nova instância do nosso storer.
func NewInMemoryGraphStore() *InMemoryGraphStore {
	return &InMemoryGraphStore{
		graph: graph.New(),
	}
}

func (s *InMemoryGraphStore) StorePage(pageURL *url.URL, status string) error {
	s.graph.AddNode(graph.Node{
		Title:  pageURL.Path,
		Status: status,
	})
	return nil
}

func (s *InMemoryGraphStore) StoreLink(sourceURL *url.URL, targetURL *url.URL) error {
	s.graph.AddEdge(graph.Edge{
		From: sourceURL.Path,
		To:   targetURL.Path,
	})
	return nil
}

func (s *InMemoryGraphStore) GetGraph() *graph.Graph {
	return s.graph
}
