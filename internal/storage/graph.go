package storage

import (
	"golinko/internal/graph"
	"net/url"
)

// InMemoryGraphStore é uma implementação de Storer que guarda o grafo em memória.
type InMemoryGraphStore struct {
	graph *graph.Graph // O grafo em memória
}

// NewInMemoryGraphStore cria uma nova instância do nosso storer.
func NewInMemoryGraphStore() *InMemoryGraphStore {
	return &InMemoryGraphStore{
		graph: graph.New(),
	}
}

// StorePage armazena informações sobre uma página visitada.
func (s *InMemoryGraphStore) StorePage(pageURL *url.URL, status string) error {
	s.graph.AddNode(graph.Node{
		Title:  pageURL.Path,
		Status: status,
	})
	return nil
}

// StoreLink armazena que uma página de origem linka para uma página de destino.
func (s *InMemoryGraphStore) StoreLink(sourceURL *url.URL, targetURL *url.URL) error {
	s.graph.AddEdge(graph.Edge{
		From: sourceURL.Path,
		To:   targetURL.Path,
	})
	return nil
}

// GetGraph retorna o grafo armazenado em memória.
func (s *InMemoryGraphStore) GetGraph() *graph.Graph {
	return s.graph
}
