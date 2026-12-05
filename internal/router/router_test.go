package router

import (
	"math"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JoaoPaulo2205/trabalho-final-ed2/internal/osm"
)

const sampleOSM = `<?xml version="1.0" encoding="UTF-8"?>
<osm version="0.6">
  <node id="1" lat="-17.7980" lon="-50.9260"/>
  <node id="2" lat="-17.7990" lon="-50.9260"/>
  <node id="3" lat="-17.8000" lon="-50.9260"/>
  <node id="4" lat="-17.8000" lon="-50.9270"/>
  <node id="5" lat="-17.8000" lon="-50.9270"/>
  <node id="6" lat="-17.8010" lon="-50.9280"/>
  <way id="100">
    <nd ref="1"/>
    <nd ref="2"/>
    <nd ref="3"/>
    <tag k="highway" v="residential"/>
    <tag k="name" v="Rua Mao Unica"/>
    <tag k="oneway" v="yes"/>
  </way>
  <way id="200">
    <nd ref="3"/>
    <nd ref="4"/>
    <tag k="highway" v="tertiary"/>
    <tag k="name" v="Avenida Dupla"/>
  </way>
  <way id="300">
    <nd ref="4"/>
    <nd ref="5"/>
    <nd ref="5"/>
    <tag k="highway" v="service"/>
  </way>
  <way id="400">
    <nd ref="5"/>
    <nd ref="6"/>
    <tag k="highway" v="residential"/>
    <tag k="name" v="Rua Contramao"/>
    <tag k="oneway" v="-1"/>
  </way>
</osm>`

func loadSampleNetwork(t *testing.T) *RoadNetwork {
	t.Helper()
	osmMap, err := osm.ParseReader(strings.NewReader(sampleOSM))
	if err != nil {
		t.Fatalf("falha ao ler XML de exemplo: %v", err)
	}
	network, err := BuildRoadNetwork(osmMap)
	if err != nil {
		t.Fatalf("falha ao montar rede: %v", err)
	}
	return network
}

func segmentIndex(network *RoadNetwork) map[[2]int64]Segment {
	index := make(map[[2]int64]Segment)
	for _, segment := range network.Segments {
		index[[2]int64{segment.From, segment.To}] = segment
	}
	return index
}

func TestBuildRoadNetworkRespectsOneway(t *testing.T) {
	segments := segmentIndex(loadSampleNetwork(t))

	if _, exists := segments[[2]int64{1, 2}]; !exists {
		t.Error("esperado trecho 1->2 na via de mao unica")
	}
	if _, exists := segments[[2]int64{2, 1}]; exists {
		t.Error("trecho 2->1 nao deveria existir em via de mao unica")
	}
}

func TestBuildRoadNetworkCreatesBothDirectionsForTwoWayStreets(t *testing.T) {
	segments := segmentIndex(loadSampleNetwork(t))

	forward, forwardExists := segments[[2]int64{3, 4}]
	backward, backwardExists := segments[[2]int64{4, 3}]
	if !forwardExists || !backwardExists {
		t.Fatal("via de mao dupla deveria gerar trechos nos dois sentidos")
	}
	if forward.Distance != backward.Distance || forward.Street != "Avenida Dupla" {
		t.Errorf("trechos inconsistentes: %+v e %+v", forward, backward)
	}
}

func TestBuildRoadNetworkReversesOnewayMinusOne(t *testing.T) {
	segments := segmentIndex(loadSampleNetwork(t))

	if _, exists := segments[[2]int64{6, 5}]; !exists {
		t.Error("oneway=-1 deveria gerar o trecho 6->5")
	}
	if _, exists := segments[[2]int64{5, 6}]; exists {
		t.Error("oneway=-1 nao deveria gerar o trecho 5->6")
	}
}

func TestBuildRoadNetworkHandlesSelfLoopsAndOverlappingNodes(t *testing.T) {
	network := loadSampleNetwork(t)
	segments := segmentIndex(network)

	for _, segment := range network.Segments {
		if segment.From == segment.To {
			t.Fatalf("auto-laco nao deveria existir: %+v", segment)
		}
		if segment.Distance <= 0 {
			t.Fatalf("trecho com peso invalido: %+v", segment)
		}
	}

	overlapping, exists := segments[[2]int64{4, 5}]
	if !exists {
		t.Fatal("nos sobrepostos distintos deveriam continuar conectados")
	}
	if overlapping.Distance != MinimumSegmentWeight {
		t.Errorf("esperado peso minimo %.1f, obtido %f", MinimumSegmentWeight, overlapping.Distance)
	}
}

func TestBuildRoadNetworkNamesVerticesByStreets(t *testing.T) {
	network := loadSampleNetwork(t)

	if len(network.Vertices) != 6 {
		t.Fatalf("esperado 6 vertices, obtido %d", len(network.Vertices))
	}
	if name := network.Vertices[3].Name; name != "Avenida Dupla x Rua Mao Unica" {
		t.Errorf("nome do cruzamento incorreto: %q", name)
	}
}

func TestBuildRoadNetworkInvalidInputs(t *testing.T) {
	if _, err := BuildRoadNetwork(nil); err == nil {
		t.Error("mapa nulo deveria retornar erro")
	}
	if _, err := BuildRoadNetwork(&osm.Map{}); err == nil {
		t.Error("mapa vazio deveria retornar erro")
	}
}

func TestServiceFindNearestVertex(t *testing.T) {
	service := NewRouterService()
	osmMap, _ := osm.ParseReader(strings.NewReader(sampleOSM))
	if err := service.LoadFromMap(osmMap); err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}

	vertex, err := service.FindNearestVertex(-17.79801, -50.92601)
	if err != nil || vertex.ID != 1 {
		t.Fatalf("esperado vertice 1, obtido %+v (erro: %v)", vertex, err)
	}

	if _, err := service.FindNearestVertex(math.NaN(), 0); err == nil {
		t.Error("coordenada NaN deveria retornar erro")
	}
	if _, err := service.FindNearestVertex(200, 0); err == nil {
		t.Error("latitude fora do intervalo deveria retornar erro")
	}
}

func TestServiceSearchVerticesByStreet(t *testing.T) {
	service := NewRouterService()
	osmMap, _ := osm.ParseReader(strings.NewReader(sampleOSM))
	if err := service.LoadFromMap(osmMap); err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}

	results := service.SearchVerticesByStreet("  mao UNICA ")
	if len(results) != 3 {
		t.Fatalf("esperado 3 vertices da Rua Mao Unica, obtido %d", len(results))
	}
	for index, expectedID := range []int64{1, 2, 3} {
		if results[index].ID != expectedID {
			t.Errorf("posicao %d: esperado %d, obtido %d", index, expectedID, results[index].ID)
		}
	}

	if results := service.SearchVerticesByStreet("   "); len(results) != 0 {
		t.Error("busca vazia deveria retornar lista vazia")
	}
	if results := service.SearchVerticesByStreet("rua inexistente"); len(results) != 0 {
		t.Error("busca sem correspondencia deveria retornar lista vazia")
	}
}

func TestServiceWithoutLoadedMapDoesNotPanic(t *testing.T) {
	service := NewRouterService()
	if _, err := service.FindNearestVertex(0, 0); err == nil {
		t.Error("servico sem mapa deveria retornar erro")
	}
	if results := service.SearchVerticesByStreet("rua"); results == nil || len(results) != 0 {
		t.Error("servico sem mapa deveria retornar lista vazia")
	}

	var nilService *RouterService
	if err := nilService.LoadFromOSM("qualquer.osm"); err == nil {
		t.Error("servico nulo deveria retornar erro")
	}
	if _, err := nilService.FindNearestVertex(0, 0); err == nil {
		t.Error("servico nulo deveria retornar erro")
	}
	if results := nilService.SearchVerticesByStreet("rua"); len(results) != 0 {
		t.Error("servico nulo deveria retornar lista vazia")
	}
	if err := service.LoadFromOSM(""); err == nil {
		t.Error("caminho vazio deveria retornar erro")
	}
}

func TestServiceLoadsLocalMap(t *testing.T) {
	service := NewRouterService()
	if err := service.LoadFromOSM(filepath.Join("..", "..", "data", "mapa.osm")); err != nil {
		t.Fatalf("falha ao carregar data/mapa.osm: %v", err)
	}

	results := service.SearchVerticesByStreet("presidente vargas")
	if len(results) == 0 {
		t.Fatal("esperado encontrar vertices da Avenida Presidente Vargas no mapa local")
	}

	nearest, err := service.FindNearestVertex(results[0].Lat, results[0].Lon)
	if err != nil || nearest.ID != results[0].ID {
		t.Errorf("vertice mais proximo deveria ser o proprio %d, obtido %+v (erro: %v)", results[0].ID, nearest, err)
	}
}
