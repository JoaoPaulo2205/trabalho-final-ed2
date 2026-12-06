package ui

import (
	"embed"
	"encoding/json"
	"io/fs"
	"net/http"
	"os"
	"sort"
	"strconv"

	"github.com/JoaoPaulo2205/trabalho-final-ed2/internal/graph"
	"github.com/JoaoPaulo2205/trabalho-final-ed2/internal/router"
)

//go:embed web/*
var webFiles embed.FS

type Server struct {
	router *router.RouterService
	g      *graph.Graph
}

type blockRequest struct {
	From int64 `json:"from"`
	To   int64 `json:"to"`
}

type edgeDTO struct {
	From    int64   `json:"from"`
	To      int64   `json:"to"`
	FromLat float64 `json:"fromLat"`
	FromLon float64 `json:"fromLon"`
	ToLat   float64 `json:"toLat"`
	ToLon   float64 `json:"toLon"`
	Weight  float64 `json:"weight"`
	Street  string  `json:"street"`
	Blocked bool    `json:"blocked"`
}

type routeDTO struct {
	Path          []graph.Vertex `json:"path"`
	Streets       []string       `json:"streets"`
	TotalDistance float64        `json:"totalDistance"`
}

func NewServer(r *router.RouterService, g *graph.Graph) *Server {
	return &Server{router: r, g: g}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	sub, _ := fs.Sub(webFiles, "web")
	mux.Handle("/", http.FileServer(http.FS(sub)))
	mux.HandleFunc("/api/config", s.handleConfig)
	mux.HandleFunc("/api/stats", s.handleStats)
	mux.HandleFunc("/api/edges", s.handleEdges)
	mux.HandleFunc("/api/blocked", s.handleBlocked)
	mux.HandleFunc("/api/nearest", s.handleNearest)
	mux.HandleFunc("/api/search", s.handleSearch)
	mux.HandleFunc("/api/route", s.handleRoute)
	mux.HandleFunc("/api/block", s.handleBlock(true))
	mux.HandleFunc("/api/unblock", s.handleBlock(false))
	return mux
}

func (s *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"mapsApiKey": os.Getenv("GOOGLE_MAPS_API_KEY"),
	})
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	vertices, edges, blocked := s.router.Stats()
	writeJSON(w, http.StatusOK, map[string]int{
		"vertices": vertices,
		"edges":    edges,
		"blocked":  blocked,
	})
}

func (s *Server) handleEdges(w http.ResponseWriter, r *http.Request) {
	if s.g == nil {
		writeJSON(w, http.StatusOK, []edgeDTO{})
		return
	}
	out := s.collectEdges(false)
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleBlocked(w http.ResponseWriter, r *http.Request) {
	if s.g == nil {
		writeJSON(w, http.StatusOK, []edgeDTO{})
		return
	}
	out := s.collectEdges(true)
	sort.Slice(out, func(i, j int) bool {
		return out[i].Street < out[j].Street
	})
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) collectEdges(onlyBlocked bool) []edgeDTO {
	out := make([]edgeDTO, 0)
	for fromID, adj := range s.g.Adj {
		fromV, okFrom := s.g.Vertices[fromID]
		if !okFrom {
			continue
		}
		for _, e := range adj {
			if onlyBlocked && !e.Blocked {
				continue
			}
			toV, okTo := s.g.Vertices[e.To]
			if !okTo {
				continue
			}
			out = append(out, edgeDTO{
				From:    fromID,
				To:      e.To,
				FromLat: fromV.Lat,
				FromLon: fromV.Lon,
				ToLat:   toV.Lat,
				ToLon:   toV.Lon,
				Weight:  e.Weight,
				Street:  e.StreetName,
				Blocked: e.Blocked,
			})
		}
	}
	return out
}

func (s *Server) handleNearest(w http.ResponseWriter, r *http.Request) {
	lat, err1 := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lon, err2 := strconv.ParseFloat(r.URL.Query().Get("lon"), 64)
	if err1 != nil || err2 != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "coordenadas invalidas"})
		return
	}

	vertex, err := s.router.FindNearestVertex(lat, lon)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, vertex)
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	results := s.router.SearchVerticesByStreet(q)
	if results == nil {
		results = []graph.Vertex{}
	}
	writeJSON(w, http.StatusOK, results)
}

func (s *Server) handleRoute(w http.ResponseWriter, r *http.Request) {
	from, err1 := strconv.ParseInt(r.URL.Query().Get("from"), 10, 64)
	to, err2 := strconv.ParseInt(r.URL.Query().Get("to"), 10, 64)
	if err1 != nil || err2 != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "parametros from e to invalidos"})
		return
	}

	route, err := s.router.FindRoute(from, to)
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}

	resolved := make([]graph.Vertex, 0, len(route.Path))
	for _, id := range route.Path {
		if v, ok := s.g.Vertices[id]; ok {
			resolved = append(resolved, v)
		}
	}

	writeJSON(w, http.StatusOK, routeDTO{
		Path:          resolved,
		Streets:       route.Streets,
		TotalDistance: route.TotalDistance,
	})
}

func (s *Server) handleBlock(block bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "use POST"})
			return
		}

		var req blockRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.From == 0 || req.To == 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON invalido"})
			return
		}

		var err error
		if block {
			err = s.router.BlockStreet(req.From, req.To)
		} else {
			err = s.router.UnblockStreet(req.From, req.To)
		}
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"status":  "ok",
			"blocked": block,
			"from":    req.From,
			"to":      req.To,
		})
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
