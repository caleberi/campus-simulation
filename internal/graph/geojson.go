package graph

import (
	"encoding/json"
	"fmt"
	"math"
)

type geoFeatureCollection struct {
	Type     string       `json:"type"`
	Features []geoFeature `json:"features"`
}

type geoFeature struct {
	Type       string         `json:"type"`
	Geometry   geoGeometry    `json:"geometry"`
	Properties map[string]any `json:"properties"`
}

type geoGeometry struct {
	Type        string          `json:"type"`
	Coordinates json.RawMessage `json:"coordinates"`
}

// FromGeoJSON builds an undirected weighted graph from campus GeoJSON.
func FromGeoJSON(data []byte) (*Graph, error) {
	var fc geoFeatureCollection
	if err := json.Unmarshal(data, &fc); err != nil {
		return nil, fmt.Errorf("geojson: %w", err)
	}
	g := New()

	// Index points first.
	type pt struct{ x, y float64 }
	points := make(map[string]pt)

	for _, f := range fc.Features {
		if f.Geometry.Type != "Point" {
			continue
		}
		var coords []float64
		if err := json.Unmarshal(f.Geometry.Coordinates, &coords); err != nil || len(coords) < 2 {
			continue
		}
		id, _ := f.Properties["id"].(string)
		if id == "" {
			continue
		}
		name, _ := f.Properties["name"].(string)
		t, _ := f.Properties["type"].(string)
		nt := NodeIntersection
		if t == "building" {
			nt = NodeBuilding
		}
		lt := LocPath
		if v, ok := f.Properties["locationType"].(string); ok {
			lt = LocationType(v)
		} else if nt == NodeBuilding {
			lt = LocAcademic
		}
		n := &Node{
			ID:           id,
			Name:         name,
			Type:         nt,
			LocationType: lt,
			X:            coords[0],
			Y:            coords[1],
		}
		g.AddNode(n)
		points[id] = pt{coords[0], coords[1]}
	}

	// Match line endpoints to nearest known nodes (exact coords).
	findNode := func(x, y float64) string {
		const eps = 1e-6
		for id, p := range points {
			if math.Abs(p.x-x) < eps && math.Abs(p.y-y) < eps {
				return id
			}
		}
		return ""
	}

	for _, f := range fc.Features {
		if f.Geometry.Type != "LineString" {
			continue
		}
		var coords [][]float64
		if err := json.Unmarshal(f.Geometry.Coordinates, &coords); err != nil || len(coords) < 2 {
			continue
		}
		id, _ := f.Properties["id"].(string)
		weight := 0.0
		switch v := f.Properties["weight"].(type) {
		case float64:
			weight = v
		case int:
			weight = float64(v)
		}
		for i := 0; i < len(coords)-1; i++ {
			a := findNode(coords[i][0], coords[i][1])
			b := findNode(coords[i+1][0], coords[i+1][1])
			if a == "" || b == "" {
				continue
			}
			eid := id
			if len(coords) > 2 {
				eid = fmt.Sprintf("%s_%d", id, i)
			}
			g.AddEdge(eid, a, b, weight)
		}
	}

	if len(g.Nodes) == 0 {
		return nil, fmt.Errorf("geojson: no nodes")
	}
	return g, nil
}
