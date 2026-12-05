package graph

type Vertex struct {
	ID   int64
	Lat  float64
	Lon  float64
	Name string
}

type Edge struct {
	To         int64
	Weight     float64
	StreetName string
	Blocked    bool
}

type RouteResult struct {
	Path          []int64
	Streets       []string
	TotalDistance float64
}
