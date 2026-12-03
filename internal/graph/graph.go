package graph

import "math"

type NodeType string

const (
	NodeBuilding     NodeType = "building"
	NodeIntersection NodeType = "intersection"
)

type LocationType string

const (
	LocDorm     LocationType = "dorm"
	LocAcademic LocationType = "academic"
	LocCafe     LocationType = "cafe"
	LocSocial   LocationType = "social"
	LocPath     LocationType = "path"
)

type Node struct {
	ID           string       `json:"id"`
	Name         string       `json:"name"`
	Type         NodeType     `json:"type"`
	LocationType LocationType `json:"locationType"`
	X            float64      `json:"x"`
	Y            float64      `json:"y"`
}

type Edge struct {
	ID     string  `json:"id"`
	From   string  `json:"from"`
	To     string  `json:"to"`
	Weight float64 `json:"weight"`
}

type Graph struct {
	Nodes map[string]*Node
	// adj[from][to] = weight
	Adj map[string]map[string]float64
	// edgeID by unordered pair key
	EdgeIDs map[string]string
}

func New() *Graph {
	return &Graph{
		Nodes:   make(map[string]*Node),
		Adj:     make(map[string]map[string]float64),
		EdgeIDs: make(map[string]string),
	}
}

func pairKey(a, b string) string {
	if a < b {
		return a + "|" + b
	}
	return b + "|" + a
}

func (g *Graph) AddNode(n *Node) {
	g.Nodes[n.ID] = n
	if g.Adj[n.ID] == nil {
		g.Adj[n.ID] = make(map[string]float64)
	}
}

func (g *Graph) AddEdge(id, from, to string, weight float64) {
	if weight <= 0 {
		a, b := g.Nodes[from], g.Nodes[to]
		if a != nil && b != nil {
			dx, dy := a.X-b.X, a.Y-b.Y
			weight = math.Hypot(dx, dy)
		} else {
			weight = 1
		}
	}
	if g.Adj[from] == nil {
		g.Adj[from] = make(map[string]float64)
	}
	if g.Adj[to] == nil {
		g.Adj[to] = make(map[string]float64)
	}
	g.Adj[from][to] = weight
	g.Adj[to][from] = weight
	g.EdgeIDs[pairKey(from, to)] = id
}

func (g *Graph) Clone() *Graph {
	out := New()
	for id, n := range g.Nodes {
		cp := *n
		out.Nodes[id] = &cp
	}
	for from, m := range g.Adj {
		out.Adj[from] = make(map[string]float64, len(m))
		for to, w := range m {
			out.Adj[from][to] = w
		}
	}
	for k, v := range g.EdgeIDs {
		out.EdgeIDs[k] = v
	}
	return out
}

func (g *Graph) MultiplyEdge(from, to string, factor float64) {
	if factor <= 0 {
		return
	}
	if w, ok := g.Adj[from][to]; ok {
		g.Adj[from][to] = w * factor
		g.Adj[to][from] = w * factor
	}
}

func (g *Graph) BuildingIDs() []string {
	ids := make([]string, 0)
	for id, n := range g.Nodes {
		if n.Type == NodeBuilding {
			ids = append(ids, id)
		}
	}
	return ids
}

// MapDTO is the JSON shape for GET /api/map.
type MapDTO struct {
	Nodes []Node `json:"nodes"`
	Edges []Edge `json:"edges"`
}

func (g *Graph) ToDTO() MapDTO {
	nodes := make([]Node, 0, len(g.Nodes))
	for _, n := range g.Nodes {
		nodes = append(nodes, *n)
	}
	seen := make(map[string]bool)
	edges := make([]Edge, 0)
	for from, m := range g.Adj {
		for to, w := range m {
			key := pairKey(from, to)
			if seen[key] {
				continue
			}
			seen[key] = true
			id := g.EdgeIDs[key]
			if id == "" {
				id = key
			}
			edges = append(edges, Edge{ID: id, From: from, To: to, Weight: w})
		}
	}
	return MapDTO{Nodes: nodes, Edges: edges}
}

func (g *Graph) Position(id string) (x, y float64, ok bool) {
	n, ok := g.Nodes[id]
	if !ok {
		return 0, 0, false
	}
	return n.X, n.Y, true
}
