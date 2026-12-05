package router

import (
	"errors"
	"math"
	"sort"
	"strings"
	"sync"

	"github.com/JoaoPaulo2205/trabalho-final-ed2/internal/graph"
	"github.com/JoaoPaulo2205/trabalho-final-ed2/internal/osm"
)

type RouterService struct {
	mu      sync.RWMutex
	network *RoadNetwork
}

func NewRouterService() *RouterService {
	return &RouterService{}
}

func (service *RouterService) LoadFromOSM(filePath string) error {
	if service == nil {
		return errors.New("servico de roteirizacao nulo")
	}

	osmMap, err := osm.Parse(filePath)
	if err != nil {
		return err
	}

	return service.LoadFromMap(osmMap)
}

func (service *RouterService) LoadFromMap(osmMap *osm.Map) error {
	if service == nil {
		return errors.New("servico de roteirizacao nulo")
	}

	network, err := BuildRoadNetwork(osmMap)
	if err != nil {
		return err
	}

	service.mu.Lock()
	service.network = network
	service.mu.Unlock()
	return nil
}

func (service *RouterService) FindNearestVertex(lat, lon float64) (graph.Vertex, error) {
	if service == nil {
		return graph.Vertex{}, errors.New("servico de roteirizacao nulo")
	}
	if !isValidCoordinate(lat, lon) {
		return graph.Vertex{}, errors.New("coordenadas invalidas")
	}

	service.mu.RLock()
	defer service.mu.RUnlock()

	if service.network == nil || len(service.network.Vertices) == 0 {
		return graph.Vertex{}, errors.New("nenhum mapa carregado")
	}

	var nearest graph.Vertex
	nearestDistance := math.MaxFloat64
	for _, vertex := range service.network.Vertices {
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

	if service.network == nil {
		return results
	}

	for _, vertex := range service.network.Vertices {
		if strings.Contains(strings.ToLower(vertex.Name), normalizedQuery) {
			results = append(results, vertex)
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].ID < results[j].ID
	})
	return results
}

func isValidCoordinate(lat, lon float64) bool {
	if math.IsNaN(lat) || math.IsNaN(lon) {
		return false
	}
	return lat >= -90 && lat <= 90 && lon >= -180 && lon <= 180
}
