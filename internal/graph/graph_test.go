package graph

import (
	"math"
	"reflect"
	"testing"
)

func buildSampleGraph(t *testing.T) *Graph {
	t.Helper()
	g := NewGraph()
	for id := int64(1); id <= 5; id++ {
		if err := g.AddVertex(Vertex{ID: id}); err != nil {
			t.Fatalf("unexpected error adding vertex %d: %v", id, err)
		}
	}
	edges := []struct {
		from   int64
		to     int64
		weight float64
		street string
	}{
		{1, 5, 500, "Via Direta"},
		{1, 2, 100, "Rua A"},
		{2, 3, 120, "Rua B"},
		{3, 4, 80, "Rua C"},
		{4, 5, 90, "Rua D"},
		{1, 4, 350, "Av Central"},
	}
	for _, e := range edges {
		if err := g.AddEdge(e.from, e.to, e.weight, e.street); err != nil {
			t.Fatalf("unexpected error adding edge %d->%d: %v", e.from, e.to, err)
		}
	}
	return g
}

func TestAddEdgeInvalidWeight(t *testing.T) {
	g := NewGraph()
	_ = g.AddVertex(Vertex{ID: 1})
	_ = g.AddVertex(Vertex{ID: 2})

	invalidWeights := []float64{0, -5.0, math.NaN(), math.Inf(1), math.Inf(-1)}
	for _, w := range invalidWeights {
		if err := g.AddEdge(1, 2, w, "Rua Invalida"); err == nil {
			t.Fatalf("expected error for invalid weight %v, got nil", w)
		}
	}
}

func TestEmptyGraphAndMissingVertex(t *testing.T) {
	var nilGraph *Graph
	if err := nilGraph.AddVertex(Vertex{ID: 1}); err == nil {
		t.Fatal("expected error when adding vertex to nil graph")
	}
	if _, err := nilGraph.ShortestPath(1, 2); err == nil {
		t.Fatal("expected error when running ShortestPath on nil graph")
	}

	g := NewGraph()
	if _, err := g.ShortestPath(1, 2); err == nil {
		t.Fatal("expected error on empty graph, got nil")
	}

	if err := g.AddVertex(Vertex{ID: 1}); err != nil {
		t.Fatalf("unexpected error adding vertex: %v", err)
	}
	if err := g.AddVertex(Vertex{ID: 1}); err == nil {
		t.Fatal("expected error adding duplicate vertex, got nil")
	}
	if _, err := g.ShortestPath(1, 99); err == nil {
		t.Fatal("expected error for missing destination vertex, got nil")
	}
	if _, err := g.ShortestPath(99, 1); err == nil {
		t.Fatal("expected error for missing origin vertex, got nil")
	}
	if err := g.BlockEdge(1, 99); err == nil {
		t.Fatal("expected error blocking edge to missing vertex, got nil")
	}
	if err := g.RemoveEdge(1, 99); err == nil {
		t.Fatal("expected error removing edge to missing vertex, got nil")
	}
	if err := g.RemoveVertex(99); err == nil {
		t.Fatal("expected error removing missing vertex, got nil")
	}
}

func TestShortestPathBasic(t *testing.T) {
	g := buildSampleGraph(t)

	res, err := g.ShortestPath(1, 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expectedPath := []int64{1, 2, 3, 4, 5}
	if !reflect.DeepEqual(res.Path, expectedPath) {
		t.Fatalf("expected path %v, got %v", expectedPath, res.Path)
	}

	expectedStreets := []string{"Rua A", "Rua B", "Rua C", "Rua D"}
	if !reflect.DeepEqual(res.Streets, expectedStreets) {
		t.Fatalf("expected streets %v, got %v", expectedStreets, res.Streets)
	}

	if res.TotalDistance != 390 {
		t.Fatalf("expected total distance 390, got %v", res.TotalDistance)
	}

	sameRes, err := g.ShortestPath(1, 1)
	if err != nil {
		t.Fatalf("unexpected error for same start and end: %v", err)
	}
	if !reflect.DeepEqual(sameRes.Path, []int64{1}) || sameRes.TotalDistance != 0 {
		t.Fatalf("unexpected result for same start and end: %+v", sameRes)
	}
}

func TestBlockAndUnblockEdge(t *testing.T) {
	g := buildSampleGraph(t)

	if err := g.BlockEdge(2, 3); err != nil {
		t.Fatalf("unexpected error blocking edge: %v", err)
	}

	resBlocked, err := g.ShortestPath(1, 5)
	if err != nil {
		t.Fatalf("unexpected error with blocked edge: %v", err)
	}

	expectedAltPath := []int64{1, 4, 5}
	if !reflect.DeepEqual(resBlocked.Path, expectedAltPath) {
		t.Fatalf("expected alternative path %v, got %v", expectedAltPath, resBlocked.Path)
	}
	if resBlocked.TotalDistance != 440 {
		t.Fatalf("expected alternative distance 440, got %v", resBlocked.TotalDistance)
	}

	if err := g.UnblockEdge(2, 3); err != nil {
		t.Fatalf("unexpected error unblocking edge: %v", err)
	}

	resRestored, err := g.ShortestPath(1, 5)
	if err != nil {
		t.Fatalf("unexpected error after unblocking edge: %v", err)
	}

	expectedOrigPath := []int64{1, 2, 3, 4, 5}
	if !reflect.DeepEqual(resRestored.Path, expectedOrigPath) {
		t.Fatalf("expected restored path %v, got %v", expectedOrigPath, resRestored.Path)
	}
	if resRestored.TotalDistance != 390 {
		t.Fatalf("expected restored distance 390, got %v", resRestored.TotalDistance)
	}
}

func TestUnreachableDestination(t *testing.T) {
	g := NewGraph()
	_ = g.AddVertex(Vertex{ID: 1})
	_ = g.AddVertex(Vertex{ID: 2})
	_ = g.AddVertex(Vertex{ID: 3})
	_ = g.AddEdge(1, 2, 50, "Rua X")

	if _, err := g.ShortestPath(1, 3); err == nil {
		t.Fatal("expected error for disconnected vertex, got nil")
	}

	if err := g.BlockEdge(1, 2); err != nil {
		t.Fatalf("unexpected error blocking edge: %v", err)
	}
	if _, err := g.ShortestPath(1, 2); err == nil {
		t.Fatal("expected error when all outgoing edges are blocked, got nil")
	}
}

func TestRemoveVertexAndEdge(t *testing.T) {
	g := buildSampleGraph(t)

	if err := g.RemoveEdge(1, 2); err != nil {
		t.Fatalf("unexpected error removing edge: %v", err)
	}
	if err := g.RemoveEdge(1, 2); err == nil {
		t.Fatal("expected error removing already removed edge, got nil")
	}

	if err := g.RemoveVertex(4); err != nil {
		t.Fatalf("unexpected error removing vertex: %v", err)
	}

	res, err := g.ShortestPath(1, 5)
	if err != nil {
		t.Fatalf("unexpected error finding path after vertex removal: %v", err)
	}
	if !reflect.DeepEqual(res.Path, []int64{1, 5}) || res.TotalDistance != 500 {
		t.Fatalf("expected direct path [1 5] with distance 500, got %+v", res)
	}
}

func BenchmarkShortestPath(b *testing.B) {
	g := NewGraph()
	const totalVertices = 500
	for i := int64(0); i < totalVertices; i++ {
		_ = g.AddVertex(Vertex{ID: i})
	}
	for i := int64(0); i < totalVertices-1; i++ {
		_ = g.AddEdge(i, i+1, float64(i%10+1), "Rua")
		if i+5 < totalVertices {
			_ = g.AddEdge(i, i+5, float64(i%7+4), "Atalho")
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := g.ShortestPath(0, totalVertices-1); err != nil {
			b.Fatalf("unexpected benchmark error: %v", err)
		}
	}
}

func TestZeroValueGraphDoesNotPanic(t *testing.T) {
	var g Graph
	if _, err := g.ShortestPath(1, 2); err == nil {
		t.Error("expected error on empty zero-value graph")
	}
	if err := g.AddEdge(1, 2, 10, "Rua"); err == nil {
		t.Error("expected error adding edge without vertices")
	}
	if err := g.BlockEdge(1, 2); err == nil {
		t.Error("expected error blocking edge on empty graph")
	}
	if err := g.RemoveVertex(1); err == nil {
		t.Error("expected error removing missing vertex")
	}
	if err := g.AddVertex(Vertex{ID: 1}); err != nil {
		t.Fatalf("unexpected error adding vertex to zero-value graph: %v", err)
	}
	if err := g.AddVertex(Vertex{ID: 2}); err != nil {
		t.Fatalf("unexpected error adding vertex to zero-value graph: %v", err)
	}
	if err := g.AddEdge(1, 2, 10, "Rua"); err != nil {
		t.Fatalf("unexpected error adding edge to zero-value graph: %v", err)
	}
	route, err := g.ShortestPath(1, 2)
	if err != nil || route.TotalDistance != 10 {
		t.Fatalf("expected route of 10, got %+v (err: %v)", route, err)
	}
}
