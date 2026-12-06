package graph

import (
	"errors"
	"math"
)

type Graph struct {
	Vertices map[int64]Vertex
	Adj      map[int64][]*Edge
}

func NewGraph() *Graph {
	return &Graph{
		Vertices: make(map[int64]Vertex),
		Adj:      make(map[int64][]*Edge),
	}
}

func (g *Graph) AddVertex(v Vertex) error {
	if g == nil {
		return errors.New("grafo nulo")
	}
	g.ensureInitialized()
	if _, exists := g.Vertices[v.ID]; exists {
		return errors.New("vértice já existe")
	}
	g.Vertices[v.ID] = v
	g.Adj[v.ID] = []*Edge{}
	return nil
}

func (g *Graph) ensureInitialized() {
	if g.Vertices == nil {
		g.Vertices = make(map[int64]Vertex)
	}
	if g.Adj == nil {
		g.Adj = make(map[int64][]*Edge)
	}
}

func (g *Graph) AddEdge(from, to int64, weight float64, street string) error {
	if g == nil {
		return errors.New("grafo nulo")
	}
	if math.IsNaN(weight) || math.IsInf(weight, 0) || weight <= 0 {
		return errors.New("o peso da aresta deve ser maior que zero")
	}
	if _, ok := g.Vertices[from]; !ok {
		return errors.New("vértice de origem não encontrado")
	}
	if _, ok := g.Vertices[to]; !ok {
		return errors.New("vértice de destino não encontrado")
	}
	for _, edge := range g.Adj[from] {
		if edge.To == to {
			return errors.New("aresta já existe")
		}
	}
	g.Adj[from] = append(g.Adj[from], &Edge{
		To:         to,
		Weight:     weight,
		StreetName: street,
		Blocked:    false,
	})
	return nil
}

func (g *Graph) RemoveVertex(id int64) error {
	if g == nil {
		return errors.New("grafo nulo")
	}
	if _, ok := g.Vertices[id]; !ok {
		return errors.New("vértice não encontrado")
	}
	delete(g.Vertices, id)
	delete(g.Adj, id)
	for fromID, edges := range g.Adj {
		filtered := edges[:0]
		for _, edge := range edges {
			if edge.To != id {
				filtered = append(filtered, edge)
			}
		}
		g.Adj[fromID] = filtered
	}
	return nil
}

func (g *Graph) RemoveEdge(from, to int64) error {
	if g == nil {
		return errors.New("grafo nulo")
	}
	if _, ok := g.Vertices[from]; !ok {
		return errors.New("vértice de origem não encontrado")
	}
	if _, ok := g.Vertices[to]; !ok {
		return errors.New("vértice de destino não encontrado")
	}
	edges := g.Adj[from]
	for i, edge := range edges {
		if edge.To == to {
			g.Adj[from] = append(edges[:i], edges[i+1:]...)
			return nil
		}
	}
	return errors.New("trecho de via não encontrado")
}

func (g *Graph) BlockEdge(from, to int64) error {
	return g.setEdgeBlocked(from, to, true)
}

func (g *Graph) UnblockEdge(from, to int64) error {
	return g.setEdgeBlocked(from, to, false)
}

func (g *Graph) setEdgeBlocked(from, to int64, blocked bool) error {
	if g == nil {
		return errors.New("grafo nulo")
	}
	if _, ok := g.Vertices[from]; !ok {
		return errors.New("vértice de origem não encontrado")
	}
	if _, ok := g.Vertices[to]; !ok {
		return errors.New("vértice de destino não encontrado")
	}
	for _, edge := range g.Adj[from] {
		if edge.To == to {
			edge.Blocked = blocked
			return nil
		}
	}
	return errors.New("trecho de via não encontrado")
}
