package router

import (
	"errors"
	"sort"
	"strings"

	"github.com/JoaoPaulo2205/trabalho-final-ed2/internal/graph"
	"github.com/JoaoPaulo2205/trabalho-final-ed2/internal/osm"
)

const MinimumSegmentWeight = 0.1

type Segment struct {
	From     int64
	To       int64
	Distance float64
	Street   string
}

type RoadNetwork struct {
	Vertices map[int64]graph.Vertex
	Segments []Segment
}

type segmentKey struct {
	from int64
	to   int64
}

func BuildRoadNetwork(osmMap *osm.Map) (*RoadNetwork, error) {
	if osmMap == nil {
		return nil, errors.New("mapa OSM nulo")
	}
	if len(osmMap.Nodes) == 0 || len(osmMap.Ways) == 0 {
		return nil, errors.New("mapa OSM sem nos ou vias")
	}

	streetNamesByNode := collectStreetNames(osmMap)
	segmentsByKey := make(map[segmentKey]Segment)
	keyOrder := make([]segmentKey, 0)

	for _, way := range osmMap.Ways {
		for index := 0; index+1 < len(way.NodeIDs); index++ {
			first, firstExists := osmMap.Nodes[way.NodeIDs[index]]
			second, secondExists := osmMap.Nodes[way.NodeIDs[index+1]]
			if !firstExists || !secondExists || first.ID == second.ID {
				continue
			}

			distance := osm.Haversine(first.Lat, first.Lon, second.Lat, second.Lon)
			if distance <= 0 {
				distance = MinimumSegmentWeight
			}

			for _, segment := range directedSegments(way, first.ID, second.ID, distance) {
				key := segmentKey{from: segment.From, to: segment.To}
				existing, exists := segmentsByKey[key]
				if !exists {
					keyOrder = append(keyOrder, key)
				}
				if !exists || segment.Distance < existing.Distance {
					segmentsByKey[key] = segment
				}
			}
		}
	}

	if len(segmentsByKey) == 0 {
		return nil, errors.New("nenhum trecho de via valido encontrado no mapa")
	}

	network := &RoadNetwork{
		Vertices: make(map[int64]graph.Vertex),
		Segments: make([]Segment, 0, len(keyOrder)),
	}

	for _, key := range keyOrder {
		segment := segmentsByKey[key]
		network.Segments = append(network.Segments, segment)
		network.addVertex(osmMap.Nodes[segment.From], streetNamesByNode)
		network.addVertex(osmMap.Nodes[segment.To], streetNamesByNode)
	}

	return network, nil
}

func directedSegments(way osm.Way, firstID, secondID int64, distance float64) []Segment {
	forward := Segment{From: firstID, To: secondID, Distance: distance, Street: way.Name}
	backward := Segment{From: secondID, To: firstID, Distance: distance, Street: way.Name}

	if !way.IsOneway() {
		return []Segment{forward, backward}
	}
	if way.IsReversed() {
		return []Segment{backward}
	}
	return []Segment{forward}
}

func collectStreetNames(osmMap *osm.Map) map[int64][]string {
	namesByNode := make(map[int64][]string)
	for _, way := range osmMap.Ways {
		if way.Name == "" {
			continue
		}
		for _, nodeID := range way.NodeIDs {
			if !containsString(namesByNode[nodeID], way.Name) {
				namesByNode[nodeID] = append(namesByNode[nodeID], way.Name)
			}
		}
	}
	for nodeID := range namesByNode {
		sort.Strings(namesByNode[nodeID])
	}
	return namesByNode
}

func (network *RoadNetwork) addVertex(node osm.Node, streetNamesByNode map[int64][]string) {
	if _, exists := network.Vertices[node.ID]; exists {
		return
	}
	network.Vertices[node.ID] = graph.Vertex{
		ID:   node.ID,
		Lat:  node.Lat,
		Lon:  node.Lon,
		Name: strings.Join(streetNamesByNode[node.ID], " x "),
	}
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
