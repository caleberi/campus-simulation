package rl

import (
	"math"
	"math/rand"

	"github.com/caleberi/campus-simulation/internal/mdp"
)

type QTable struct {
	Values map[string]map[mdp.Action]float64
}

func NewQTable() *QTable {
	return &QTable{Values: make(map[string]map[mdp.Action]float64)}
}

func (q *QTable) Ensure(state string, actions []mdp.Action) {
	if _, ok := q.Values[state]; ok {
		return
	}
	m := make(map[mdp.Action]float64, len(actions))
	for _, a := range actions {
		m[a] = 0
	}
	q.Values[state] = m
}

func (q *QTable) Get(state string, a mdp.Action) float64 {
	if m, ok := q.Values[state]; ok {
		return m[a]
	}
	return 0
}

func (q *QTable) Max(state string, actions []mdp.Action) (mdp.Action, float64) {
	q.Ensure(state, actions)
	best := actions[0]
	bestV := math.Inf(-1)
	for _, a := range actions {
		v := q.Values[state][a]
		if v > bestV {
			bestV = v
			best = a
		}
	}
	return best, bestV
}

func (q *QTable) Update(state string, a mdp.Action, reward float64, next string, nextActions []mdp.Action, alpha, gamma float64) {
	q.Ensure(state, mdp.AllActions)
	q.Ensure(next, nextActions)
	_, maxNext := q.Max(next, nextActions)
	old := q.Values[state][a]
	q.Values[state][a] = old + alpha*(reward+gamma*maxNext-old)
}

func (q *QTable) EpsilonGreedy(state string, actions []mdp.Action, epsilon float64, rng *rand.Rand) mdp.Action {
	q.Ensure(state, actions)
	if rng.Float64() < epsilon {
		return actions[rng.Intn(len(actions))]
	}
	a, _ := q.Max(state, actions)
	return a
}

func (q *QTable) Size() int {
	return len(q.Values)
}

type PolicySummary struct {
	AgentID   int            `json:"agentId"`
	States    int            `json:"states"`
	GreedyTop map[string]int `json:"greedyActionCounts"`
}

func (q *QTable) Summarize(agentID int) PolicySummary {
	counts := map[string]int{}
	for _, m := range q.Values {
		best := mdp.ActRest
		bestV := math.Inf(-1)
		for a, v := range m {
			if v > bestV {
				bestV = v
				best = a
			}
		}
		counts[string(best)]++
	}
	return PolicySummary{AgentID: agentID, States: len(q.Values), GreedyTop: counts}
}
