package graph

import "testing"

func TestShortestPathSample(t *testing.T) {
	g := New()
	g.AddNode(&Node{ID: "A", X: 0, Y: 0})
	g.AddNode(&Node{ID: "B", X: 10, Y: 0})
	g.AddNode(&Node{ID: "C", X: 10, Y: 10})
	g.AddEdge("e1", "A", "B", 10)
	g.AddEdge("e2", "B", "C", 10)
	g.AddEdge("e3", "A", "C", 100)

	pr, ok := g.ShortestPath("A", "C")
	if !ok {
		t.Fatal("expected path")
	}
	if pr.Cost != 20 {
		t.Fatalf("cost=%v want 20", pr.Cost)
	}
	if len(pr.NodeIDs) != 3 || pr.NodeIDs[1] != "B" {
		t.Fatalf("path=%v", pr.NodeIDs)
	}
}
