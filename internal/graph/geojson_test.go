package graph

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFromSampleGeoJSON(t *testing.T) {
	path := filepath.Join("..", "..", "data", "sample-campus.geojson")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	g, err := FromGeoJSON(b)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := g.Nodes["DORM"]; !ok {
		t.Fatal("missing DORM")
	}
	pr, ok := g.ShortestPath("DORM", "ENG")
	if !ok || pr.Cost <= 0 {
		t.Fatalf("path DORM→ENG ok=%v cost=%v", ok, pr.Cost)
	}
}
