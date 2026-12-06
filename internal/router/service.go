package router

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"

	"github.com/JoaoPaulo2205/trabalho-final-ed2/internal/graph"
	"github.com/JoaoPaulo2205/trabalho-final-ed2/internal/osm"
)

var (
	ErrNilService   = errors.New("servico de roteirizacao nulo")
	ErrMapNotLoaded = errors.New("nenhum mapa carregado")
)

type RouterService struct {
	mu    sync.RWMutex
	graph *graph.Graph
}

func NewRouterService() *RouterService {
	return &RouterService{}
}

func (service *RouterService) LoadFromOSM(filePath string) error {
	if service == nil {
		return ErrNilService
	}

	osmMap, err := osm.Parse(filePath)
	if err != nil {
		return err
	}

	return service.LoadFromMap(osmMap)
}

func (service *RouterService) LoadFromMap(osmMap *osm.Map) error {
	if service == nil {
		return ErrNilService
	}

	network, err := BuildRoadNetwork(osmMap)
	if err != nil {
		return err
	}

	roadGraph, err := buildGraph(network)
	if err != nil {
		return err
	}

	service.mu.Lock()
	service.graph = roadGraph
	service.mu.Unlock()
	return nil
}

func buildGraph(network *RoadNetwork) (*graph.Graph, error) {
	roadGraph := graph.NewGraph()

	for _, vertex := range network.Vertices {
		if err := roadGraph.AddVertex(vertex); err != nil {
			return nil, fmt.Errorf("falha ao adicionar vertice %d: %w", vertex.ID, err)
		}
	}

	for _, segment := range network.Segments {
		if err := roadGraph.AddEdge(segment.From, segment.To, segment.Distance, segment.Street); err != nil {
			return nil, fmt.Errorf("falha ao adicionar aresta %d -> %d: %w", segment.From, segment.To, err)
		}
	}

	return roadGraph, nil
}

func (service *RouterService) FindRoute(startID, endID int64) (graph.RouteResult, error) {
	if service == nil {
		return graph.RouteResult{}, ErrNilService
	}

	service.mu.RLock()
	defer service.mu.RUnlock()

	if service.graph == nil {
		return graph.RouteResult{}, ErrMapNotLoaded
	}

	route, err := service.graph.ShortestPath(startID, endID)
	if err != nil {
		return graph.RouteResult{}, fmt.Errorf("falha ao calcular rota de %d para %d: %w", startID, endID, err)
	}
	return route, nil
}

func (service *RouterService) FindNearestVertex(lat, lon float64) (graph.Vertex, error) {
	if service == nil {
		return graph.Vertex{}, ErrNilService
	}
	if !isValidCoordinate(lat, lon) {
		return graph.Vertex{}, errors.New("coordenadas invalidas")
	}

	service.mu.RLock()
	defer service.mu.RUnlock()

	if service.graph == nil || len(service.graph.Vertices) == 0 {
		return graph.Vertex{}, ErrMapNotLoaded
	}

	var nearest graph.Vertex
	nearestDistance := math.MaxFloat64
	for _, vertex := range service.graph.Vertices {
		distance := osm.Haversine(lat, lon, vertex.Lat, vertex.Lon)
		if distance < nearestDistance || (distance == nearestDistance && vertex.ID < nearest.ID) {
			nearestDistance = distance
			nearest = vertex
		}
	}

	return nearest, nil
}

func (service *RouterService) SearchVerticesByStreet(query string) []graph.Vertex {
	results := make([]graph.Vertex, 0)
	if service == nil {
		return results
	}

	normalizedQuery := strings.ToLower(strings.TrimSpace(query))
	if normalizedQuery == "" {
		return results
	}

	service.mu.RLock()
	defer service.mu.RUnlock()

	if service.graph == nil {
		return results
	}

	for _, vertex := range service.graph.Vertices {
		if strings.Contains(strings.ToLower(vertex.Name), normalizedQuery) {
			results = append(results, vertex)
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].ID < results[j].ID
	})
	return results
}

func (service *RouterService) BlockStreet(fromID, toID int64) error {
	return service.setStreetBlocked(fromID, toID, true)
}

func (service *RouterService) UnblockStreet(fromID, toID int64) error {
	return service.setStreetBlocked(fromID, toID, false)
}

func (service *RouterService) setStreetBlocked(fromID, toID int64, blocked bool) error {
	if service == nil {
		return ErrNilService
	}

	service.mu.Lock()
	defer service.mu.Unlock()

	if service.graph == nil {
		return ErrMapNotLoaded
	}

	var err error
	if blocked {
		err = service.graph.BlockEdge(fromID, toID)
	} else {
		err = service.graph.UnblockEdge(fromID, toID)
	}
	if err != nil {
		return fmt.Errorf("falha ao alterar interdicao de %d para %d: %w", fromID, toID, err)
	}
	return nil
}

func (service *RouterService) Stats() (vertices int, edges int, blocked int) {
	if service == nil {
		return 0, 0, 0
	}

	service.mu.RLock()
	defer service.mu.RUnlock()

	if service.graph == nil {
		return 0, 0, 0
	}

	for _, adjacentEdges := range service.graph.Adj {
		for _, edge := range adjacentEdges {
			edges++
			if edge.Blocked {
				blocked++
			}
		}
	}
	return len(service.graph.Vertices), edges, blocked
}

func isValidCoordinate(lat, lon float64) bool {
	if math.IsNaN(lat) || math.IsNaN(lon) {
		return false
	}
	return lat >= -90 && lat <= 90 && lon >= -180 && lon <= 180
}

func (service *RouterService) Graph() *graph.Graph {
	if service == nil {
		return nil
	}

	service.mu.RLock()
	defer service.mu.RUnlock()

	return service.graph
}
