package osm

import (
	"math"
	"path/filepath"
	"strings"
	"testing"
)

func TestHaversineSamePointIsZero(t *testing.T) {
	distance := Haversine(-17.7985, -50.9265, -17.7985, -50.9265)
	if distance != 0 {
		t.Fatalf("esperado 0, obtido %f", distance)
	}
}

func TestHaversineOneDegreeOfLatitude(t *testing.T) {
	distance := Haversine(0, 0, 1, 0)
	expected := 111194.93
	if math.Abs(distance-expected) > 1 {
		t.Fatalf("esperado ~%.2f m, obtido %.2f m", expected, distance)
	}
}

func TestHaversineKnownCities(t *testing.T) {
	distance := Haversine(-16.6869, -49.2648, -15.7939, -47.8828)
	expectedKm := 178.0
	if math.Abs(distance/1000-expectedKm) > 3 {
		t.Fatalf("Goiania-Brasilia esperado ~%.0f km, obtido %.1f km", expectedKm, distance/1000)
	}
}

func TestHaversineIsSymmetric(t *testing.T) {
	forward := Haversine(-17.7985, -50.9265, -17.8011, -50.9300)
	backward := Haversine(-17.8011, -50.9300, -17.7985, -50.9265)
	if math.Abs(forward-backward) > 1e-9 {
		t.Fatalf("distancias diferentes: %f e %f", forward, backward)
	}
	if forward <= 0 {
		t.Fatalf("distancia deveria ser positiva, obtido %f", forward)
	}
}

const sampleOSM = `<?xml version="1.0" encoding="UTF-8"?>
<osm version="0.6">
  <node id="1" lat="-17.7980" lon="-50.9260"/>
  <node id="2" lat="-17.7990" lon="-50.9270"/>
  <node id="3" lat="-17.8000" lon="-50.9280"/>
  <node id="4" lat="-17.8010" lon="-50.9290">
    <tag k="highway" v="traffic_signals"/>
  </node>
  <way id="100">
    <nd ref="1"/>
    <nd ref="2"/>
    <nd ref="3"/>
    <tag k="highway" v="residential"/>
    <tag k="name" v="Rua Teste"/>
    <tag k="oneway" v="yes"/>
  </way>
  <way id="200">
    <nd ref="3"/>
    <nd ref="4"/>
    <tag k="highway" v="tertiary"/>
    <tag k="name" v="Avenida Teste"/>
  </way>
  <way id="300">
    <nd ref="1"/>
    <nd ref="4"/>
    <tag k="building" v="yes"/>
  </way>
  <way id="400">
    <nd ref="2"/>
    <nd ref="999"/>
    <tag k="highway" v="service"/>
  </way>
</osm>`

func TestParseReaderExtractsNodesAndHighways(t *testing.T) {
	parsed, err := ParseReader(strings.NewReader(sampleOSM))
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}

	if len(parsed.Nodes) != 4 {
		t.Fatalf("esperado 4 nos, obtido %d", len(parsed.Nodes))
	}
	if len(parsed.Ways) != 2 {
		t.Fatalf("esperado 2 vias com highway validas, obtido %d", len(parsed.Ways))
	}

	first := parsed.Ways[0]
	if first.Name != "Rua Teste" || !first.IsOneway() || len(first.NodeIDs) != 3 {
		t.Fatalf("via 100 lida incorretamente: %+v", first)
	}

	second := parsed.Ways[1]
	if second.Name != "Avenida Teste" || second.IsOneway() {
		t.Fatalf("via 200 lida incorretamente: %+v", second)
	}
}

func TestWayOnewayValues(t *testing.T) {
	cases := map[string]struct {
		oneway   bool
		reversed bool
	}{
		"yes": {true, false},
		"YES": {true, false},
		"1":   {true, false},
		"-1":  {true, true},
		"no":  {false, false},
		"":    {false, false},
	}

	for value, expected := range cases {
		way := Way{Oneway: value}
		if way.IsOneway() != expected.oneway || way.IsReversed() != expected.reversed {
			t.Errorf("oneway=%q: esperado (%v,%v), obtido (%v,%v)",
				value, expected.oneway, expected.reversed, way.IsOneway(), way.IsReversed())
		}
	}
}

func TestParseReaderInvalidInputs(t *testing.T) {
	if _, err := ParseReader(nil); err == nil {
		t.Error("leitor nulo deveria retornar erro")
	}
	if _, err := ParseReader(strings.NewReader("isso nao e xml")); err == nil {
		t.Error("XML invalido deveria retornar erro")
	}
	if _, err := ParseReader(strings.NewReader(`<osm><node id="1" lat="0" lon="0"/></osm>`)); err == nil {
		t.Error("mapa sem vias deveria retornar erro")
	}
}

func TestParseInvalidPaths(t *testing.T) {
	if _, err := Parse(""); err == nil {
		t.Error("caminho vazio deveria retornar erro")
	}
	if _, err := Parse(filepath.Join(t.TempDir(), "inexistente.osm")); err == nil {
		t.Error("arquivo inexistente deveria retornar erro")
	}
}

func TestParseLocalMapFile(t *testing.T) {
	parsed, err := Parse(filepath.Join("..", "..", "data", "mapa.osm"))
	if err != nil {
		t.Fatalf("falha ao carregar data/mapa.osm: %v", err)
	}
	if len(parsed.Nodes) == 0 || len(parsed.Ways) == 0 {
		t.Fatalf("mapa local vazio: %d nos, %d vias", len(parsed.Nodes), len(parsed.Ways))
	}

	onewayCount := 0
	namedCount := 0
	for _, way := range parsed.Ways {
		if way.IsOneway() {
			onewayCount++
		}
		if way.Name != "" {
			namedCount++
		}
		for _, nodeID := range way.NodeIDs {
			if _, exists := parsed.Nodes[nodeID]; !exists {
				t.Fatalf("via %d referencia no inexistente %d", way.ID, nodeID)
			}
		}
	}

	if onewayCount == 0 {
		t.Error("esperado ao menos uma via de mao unica no mapa local")
	}
	if namedCount == 0 {
		t.Error("esperado ao menos uma via com nome no mapa local")
	}
}
