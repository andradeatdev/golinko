package graph

import "encoding/json"

type Graph struct {
	Nodes []Node
	Edges []Edge
}

type Node struct {
	Title  string
	Status string
}

type Edge struct {
	From string
	To   string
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
