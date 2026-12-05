package ui

import (
	"embed"
	"encoding/json"
	"io/fs"
	"math"
	"net/http"
	"os"
	"sort"
	"strconv"
	"sync"
)

//go:embed web/*
var webFiles embed.FS

type Vertex struct {
	ID   int     `json:"id"`
	Name string  `json:"name"`
	Lat  float64 `json:"lat"`
	Lon  float64 `json:"lon"`
}

type Edge struct {
	From     int     `json:"from"`
	To       int     `json:"to"`
	FromLat  float64 `json:"fromLat"`
	FromLon  float64 `json:"fromLon"`
	ToLat    float64 `json:"toLat"`
	ToLon    float64 `json:"toLon"`
	Distance float64 `json:"distance"`
	Street   string  `json:"street"`
	Blocked  bool    `json:"blocked"`
}

type RouteResponse struct {
	Path          []Vertex `json:"path"`
	Streets       []string `json:"streets"`
	TotalDistance float64  `json:"totalDistance"`
}

type MockServer struct {
	mu       sync.RWMutex
	vertices map[int]Vertex
	edges    []*Edge
	blocked  map[string]bool
}

func NewMockServer() *MockServer {
	s := &MockServer{
		vertices: map[int]Vertex{
			1: {ID: 1, Name: "Av. Presidente Vargas x R. Joaquim Fonseca", Lat: -17.7915, Lon: -50.9192},
			2: {ID: 2, Name: "Av. Presidente Vargas x R. Rafael Nascimento", Lat: -17.7915, Lon: -50.9165},
			3: {ID: 3, Name: "Av. Presidente Vargas x R. Costa Gomes", Lat: -17.7915, Lon: -50.9138},
			4: {ID: 4, Name: "R. Gumercindo Ferreira x R. Joaquim Fonseca", Lat: -17.7938, Lon: -50.9192},
			5: {ID: 5, Name: "R. Gumercindo Ferreira x R. Rafael Nascimento", Lat: -17.7938, Lon: -50.9165},
			6: {ID: 6, Name: "R. Gumercindo Ferreira x R. Costa Gomes", Lat: -17.7938, Lon: -50.9138},
			7: {ID: 7, Name: "R. Coronel Vaiano x R. Joaquim Fonseca", Lat: -17.7961, Lon: -50.9192},
			8: {ID: 8, Name: "R. Coronel Vaiano x R. Rafael Nascimento", Lat: -17.7961, Lon: -50.9165},
			9: {ID: 9, Name: "R. Coronel Vaiano x R. Costa Gomes", Lat: -17.7961, Lon: -50.9138},
		},
		blocked: make(map[string]bool),
	}

	raw := []struct {
		u, v   int
		street string
	}{
		{1, 2, "Av. Presidente Vargas"},
		{2, 3, "Av. Presidente Vargas"},
		{4, 5, "R. Gumercindo Ferreira"},
		{5, 6, "R. Gumercindo Ferreira"},
		{7, 8, "R. Coronel Vaiano"},
		{8, 9, "R. Coronel Vaiano"},
		{1, 4, "R. Joaquim Fonseca"},
		{4, 7, "R. Joaquim Fonseca"},
		{2, 5, "R. Rafael Nascimento"},
		{5, 8, "R. Rafael Nascimento"},
		{3, 6, "R. Costa Gomes"},
		{6, 9, "R. Costa Gomes"},
		{2, 4, "Tv. Dona Maricota"},
		{5, 9, "Av. João Belo"},
	}

	for _, r := range raw {
		u := s.vertices[r.u]
		v := s.vertices[r.v]
		d := haversine(u.Lat, u.Lon, v.Lat, v.Lon)
		s.edges = append(s.edges,
			&Edge{From: u.ID, To: v.ID, FromLat: u.Lat, FromLon: u.Lon, ToLat: v.Lat, ToLon: v.Lon, Distance: d, Street: r.street},
			&Edge{From: v.ID, To: u.ID, FromLat: v.Lat, FromLon: v.Lon, ToLat: u.Lat, ToLon: u.Lon, Distance: d, Street: r.street},
		)
	}

	return s
}

func (s *MockServer) Handler() http.Handler {
	mux := http.NewServeMux()
	sub, _ := fs.Sub(webFiles, "web")
	mux.Handle("/", http.FileServer(http.FS(sub)))
	mux.HandleFunc("/api/config", s.handleConfig)
	mux.HandleFunc("/api/stats", s.handleStats)
	mux.HandleFunc("/api/edges", s.handleEdges)
	mux.HandleFunc("/api/nearest", s.handleNearest)
	mux.HandleFunc("/api/route", s.handleRoute)
	mux.HandleFunc("/api/block", s.handleBlock(true))
	mux.HandleFunc("/api/unblock", s.handleBlock(false))
	mux.HandleFunc("/api/blocked", s.handleBlockedList)
	return mux
}

func (s *MockServer) handleConfig(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"mapsApiKey": os.Getenv("GOOGLE_MAPS_API_KEY"),
	})
}

func (s *MockServer) handleStats(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	writeJSON(w, http.StatusOK, map[string]int{
		"vertices": len(s.vertices),
		"edges":    len(s.edges) / 2,
		"blocked":  len(s.blocked),
	})
}

func (s *MockServer) handleEdges(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Edge, 0, len(s.edges))
	for _, e := range s.edges {
		cp := *e
		cp.Blocked = s.blocked[edgeKey(e.From, e.To)]
		out = append(out, cp)
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *MockServer) handleNearest(w http.ResponseWriter, r *http.Request) {
	lat, err1 := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lon, err2 := strconv.ParseFloat(r.URL.Query().Get("lon"), 64)
	if err1 != nil || err2 != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "coordenadas inválidas"})
		return
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	var best Vertex
	bestDist := math.MaxFloat64
	for _, v := range s.vertices {
		d := haversine(lat, lon, v.Lat, v.Lon)
		if d < bestDist {
			bestDist = d
			best = v
		}
	}
	writeJSON(w, http.StatusOK, best)
}

func (s *MockServer) handleRoute(w http.ResponseWriter, r *http.Request) {
	from, err1 := strconv.Atoi(r.URL.Query().Get("from"))
	to, err2 := strconv.Atoi(r.URL.Query().Get("to"))
	if err1 != nil || err2 != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "parâmetros from e to inválidos"})
		return
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	if _, ok := s.vertices[from]; !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "vértice de origem não encontrado"})
		return
	}
	if _, ok := s.vertices[to]; !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "vértice de destino não encontrado"})
		return
	}

	dist := make(map[int]float64)
	prev := make(map[int]int)
	prevStreet := make(map[int]string)
	visited := make(map[int]bool)

	for id := range s.vertices {
		dist[id] = math.MaxFloat64
	}
	dist[from] = 0

	for len(visited) < len(s.vertices) {
		u := -1
		minD := math.MaxFloat64
		for id, d := range dist {
			if !visited[id] && d < minD {
				minD = d
				u = id
			}
		}
		if u == -1 || u == to {
			break
		}
		visited[u] = true

		for _, e := range s.edges {
			if e.From != u || s.blocked[edgeKey(e.From, e.To)] {
				continue
			}
			alt := dist[u] + e.Distance
			if alt < dist[e.To] {
				dist[e.To] = alt
				prev[e.To] = u
				prevStreet[e.To] = e.Street
			}
		}
	}

	if dist[to] == math.MaxFloat64 {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{
			"error": "Nenhum caminho disponível: as vias de acesso estão interditadas.",
		})
		return
	}

	var path []Vertex
	var streets []string
	curr := to
	for {
		path = append([]Vertex{s.vertices[curr]}, path...)
		if curr == from {
			break
		}
		streets = append([]string{prevStreet[curr]}, streets...)
		curr = prev[curr]
	}

	writeJSON(w, http.StatusOK, RouteResponse{
		Path:          path,
		Streets:       streets,
		TotalDistance: math.Round(dist[to]*10) / 10,
	})
}

func (s *MockServer) handleBlock(block bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "use POST"})
			return
		}
		var req struct {
			From int `json:"from"`
			To   int `json:"to"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido"})
			return
		}

		s.mu.Lock()
		key := edgeKey(req.From, req.To)
		if block {
			s.blocked[key] = true
		} else {
			delete(s.blocked, key)
		}
		s.mu.Unlock()

		writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "blocked": block})
	}
}

func (s *MockServer) handleBlockedList(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	seen := make(map[string]bool)
	var list []Edge
	for _, e := range s.edges {
		key := edgeKey(e.From, e.To)
		if s.blocked[key] && !seen[key] {
			seen[key] = true
			cp := *e
			cp.Blocked = true
			list = append(list, cp)
		}
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].Street < list[j].Street
	})
	if list == nil {
		list = []Edge{}
	}
	writeJSON(w, http.StatusOK, list)
}

func edgeKey(a, b int) string {
	if a > b {
		a, b = b, a
	}
	return strconv.Itoa(a) + "-" + strconv.Itoa(b)
}

func haversine(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371000.0
	p1 := lat1 * math.Pi / 180
	p2 := lat2 * math.Pi / 180
	dp := (lat2 - lat1) * math.Pi / 180
	dl := (lon2 - lon1) * math.Pi / 180
	a := math.Sin(dp/2)*math.Sin(dp/2) + math.Cos(p1)*math.Cos(p2)*math.Sin(dl/2)*math.Sin(dl/2)
	return R * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
