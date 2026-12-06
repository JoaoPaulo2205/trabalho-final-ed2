package graph

import (
	"errors"
	"math"
)

func (g *Graph) ShortestPath(startID, endID int64) (RouteResult, error) {
	if g == nil || len(g.Vertices) == 0 {
		return RouteResult{}, errors.New("nenhum mapa carregado")
	}
	if _, ok := g.Vertices[startID]; !ok {
		return RouteResult{}, errors.New("vértice de origem não encontrado")
	}
	if _, ok := g.Vertices[endID]; !ok {
		return RouteResult{}, errors.New("vértice de destino não encontrado")
	}
	if startID == endID {
		return RouteResult{
			Path:          []int64{startID},
			Streets:       []string{},
			TotalDistance: 0,
		}, nil
	}

	dist := make(map[int64]float64, len(g.Vertices))
	for id := range g.Vertices {
		dist[id] = math.Inf(1)
	}
	dist[startID] = 0

	prev := make(map[int64]int64)
	prevStreet := make(map[int64]string)
	visited := make(map[int64]bool)

	pq := newMinHeap()
	pq.Push(heapItem{VertexID: startID, Dist: 0})

	for pq.Len() > 0 {
		curr, ok := pq.Pop()
		if !ok {
			break
		}
		if visited[curr.VertexID] {
			continue
		}
		visited[curr.VertexID] = true

		if curr.VertexID == endID {
			break
		}

		for _, edge := range g.Adj[curr.VertexID] {
			if edge.Blocked || visited[edge.To] {
				continue
			}
			newDist := curr.Dist + edge.Weight
			if newDist < dist[edge.To] {
				dist[edge.To] = newDist
				prev[edge.To] = curr.VertexID
				prevStreet[edge.To] = edge.StreetName
				pq.Push(heapItem{VertexID: edge.To, Dist: newDist})
			}
		}
	}

	if math.IsInf(dist[endID], 1) {
		return RouteResult{}, errors.New("destino inalcançável com as interdições atuais")
	}

	var reversedPath []int64
	var reversedStreets []string
	curr := endID
	for {
		reversedPath = append(reversedPath, curr)
		if curr == startID {
			break
		}
		street := prevStreet[curr]
		reversedStreets = append(reversedStreets, street)
		parent, ok := prev[curr]
		if !ok {
			return RouteResult{}, errors.New("destino inalcançável com as interdições atuais")
		}
		curr = parent
	}

	path := make([]int64, len(reversedPath))
	for i := range reversedPath {
		path[i] = reversedPath[len(reversedPath)-1-i]
	}

	streets := make([]string, len(reversedStreets))
	for i := range reversedStreets {
		streets[i] = reversedStreets[len(reversedStreets)-1-i]
	}

	return RouteResult{
		Path:          path,
		Streets:       streets,
		TotalDistance: dist[endID],
	}, nil
}
