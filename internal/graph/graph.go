package graph

import (
	"encoding/json"
)

type Graph struct {
	Nodes []Node `json:"nodes"`
	Edges []Edge `json:"edges"`
}

type Node struct {
	Title  string `json:"title"`
	Status string `json:"status"`
}

type Edge struct {
	From string `json:"from"`
	To   string `json:"to"`
}

func New() *Graph {
	return &Graph{}
}

func (g *Graph) AddNode(node Node) {
	g.Nodes = append(g.Nodes, node)
}

func (g *Graph) AddEdge(edge Edge) {
	g.Edges = append(g.Edges, edge)
}

func (g *Graph) GetNodes() []Node {
	return g.Nodes
}

func (g *Graph) GetEdges() []Edge {
	return g.Edges
}

func (g *Graph) ToJSON() ([]byte, error) {
	return json.MarshalIndent(g, "", "  ")
}
