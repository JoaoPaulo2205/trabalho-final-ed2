package osm

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

type Node struct {
	ID  int64
	Lat float64
	Lon float64
}

type Way struct {
	ID      int64
	NodeIDs []int64
	Name    string
	Highway string
	Oneway  string
}

type Map struct {
	Nodes map[int64]Node
	Ways  []Way
}

func (w Way) IsOneway() bool {
	switch strings.ToLower(strings.TrimSpace(w.Oneway)) {
	case "yes", "true", "1", "-1":
		return true
	}
	return false
}

func (w Way) IsReversed() bool {
	return strings.TrimSpace(w.Oneway) == "-1"
}

type xmlOSM struct {
	Nodes []xmlNode `xml:"node"`
	Ways  []xmlWay  `xml:"way"`
}

type xmlNode struct {
	ID  int64   `xml:"id,attr"`
	Lat float64 `xml:"lat,attr"`
	Lon float64 `xml:"lon,attr"`
}

type xmlWay struct {
	ID       int64        `xml:"id,attr"`
	NodeRefs []xmlNodeRef `xml:"nd"`
	Tags     []xmlTag     `xml:"tag"`
}

type xmlNodeRef struct {
	Ref int64 `xml:"ref,attr"`
}

type xmlTag struct {
	Key   string `xml:"k,attr"`
	Value string `xml:"v,attr"`
}

func Parse(filePath string) (*Map, error) {
	if strings.TrimSpace(filePath) == "" {
		return nil, errors.New("caminho do arquivo OSM vazio")
	}

	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("falha ao abrir arquivo OSM %q: %w", filePath, err)
	}
	defer file.Close()

	return ParseReader(file)
}

func ParseReader(reader io.Reader) (*Map, error) {
	if reader == nil {
		return nil, errors.New("leitor OSM nulo")
	}

	var raw xmlOSM
	if err := xml.NewDecoder(reader).Decode(&raw); err != nil {
		return nil, fmt.Errorf("falha ao decodificar XML OSM: %w", err)
	}

	result := &Map{
		Nodes: make(map[int64]Node, len(raw.Nodes)),
		Ways:  make([]Way, 0, len(raw.Ways)),
	}

	for _, rawNode := range raw.Nodes {
		if !isValidCoordinate(rawNode.Lat, rawNode.Lon) {
			continue
		}
		result.Nodes[rawNode.ID] = Node{ID: rawNode.ID, Lat: rawNode.Lat, Lon: rawNode.Lon}
	}

	for _, rawWay := range raw.Ways {
		way, ok := buildWay(rawWay, result.Nodes)
		if ok {
			result.Ways = append(result.Ways, way)
		}
	}

	if len(result.Ways) == 0 {
		return nil, errors.New("nenhuma via com tag highway encontrada no mapa")
	}

	return result, nil
}

func buildWay(rawWay xmlWay, nodes map[int64]Node) (Way, bool) {
	way := Way{ID: rawWay.ID}

	for _, tag := range rawWay.Tags {
		switch tag.Key {
		case "highway":
			way.Highway = tag.Value
		case "name":
			way.Name = strings.TrimSpace(tag.Value)
		case "oneway":
			way.Oneway = tag.Value
		}
	}

	if way.Highway == "" {
		return Way{}, false
	}

	way.NodeIDs = make([]int64, 0, len(rawWay.NodeRefs))
	for _, nodeRef := range rawWay.NodeRefs {
		if _, exists := nodes[nodeRef.Ref]; exists {
			way.NodeIDs = append(way.NodeIDs, nodeRef.Ref)
		}
	}

	if len(way.NodeIDs) < 2 {
		return Way{}, false
	}

	return way, true
}

func isValidCoordinate(lat, lon float64) bool {
	return lat >= -90 && lat <= 90 && lon >= -180 && lon <= 180
}
