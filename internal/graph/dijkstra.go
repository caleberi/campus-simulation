package graph

import (
	"container/heap"
	"math"
)

type PathResult struct {
	NodeIDs []string
	Cost    float64
}

type pqItem struct {
	id       string
	priority float64
	index    int
}

type priorityQueue []*pqItem

func (pq priorityQueue) Len() int           { return len(pq) }
func (pq priorityQueue) Less(i, j int) bool { return pq[i].priority < pq[j].priority }
func (pq priorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].index = i
	pq[j].index = j
}
func (pq *priorityQueue) Push(x any) {
	n := len(*pq)
	item := x.(*pqItem)
	item.index = n
	*pq = append(*pq, item)
}
func (pq *priorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	item.index = -1
	*pq = old[:n-1]
	return item
}

// ShortestPath returns the lowest-cost node path from → to.
func (g *Graph) ShortestPath(from, to string) (PathResult, bool) {
	if from == to {
		return PathResult{NodeIDs: []string{from}, Cost: 0}, true
	}
	if _, ok := g.Nodes[from]; !ok {
		return PathResult{}, false
	}
	if _, ok := g.Nodes[to]; !ok {
		return PathResult{}, false
	}

	dist := make(map[string]float64, len(g.Nodes))
	prev := make(map[string]string, len(g.Nodes))
	for id := range g.Nodes {
		dist[id] = math.Inf(1)
	}
	dist[from] = 0

	pq := &priorityQueue{}
	heap.Init(pq)
	heap.Push(pq, &pqItem{id: from, priority: 0})

	for pq.Len() > 0 {
		cur := heap.Pop(pq).(*pqItem)
		if cur.id == to {
			break
		}
		if cur.priority > dist[cur.id] {
			continue
		}
		for nb, w := range g.Adj[cur.id] {
			alt := dist[cur.id] + w
			if alt < dist[nb] {
				dist[nb] = alt
				prev[nb] = cur.id
				heap.Push(pq, &pqItem{id: nb, priority: alt})
			}
		}
	}

	if math.IsInf(dist[to], 1) {
		return PathResult{}, false
	}

	var rev []string
	for at := to; at != ""; at = prev[at] {
		rev = append(rev, at)
		if at == from {
			break
		}
	}
	path := make([]string, 0, len(rev))
	for i := len(rev) - 1; i >= 0; i-- {
		path = append(path, rev[i])
	}
	return PathResult{NodeIDs: path, Cost: dist[to]}, true
}
