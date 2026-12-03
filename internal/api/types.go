package api

import (
	"github.com/caleberi/campus-simulation/internal/events"
	"github.com/caleberi/campus-simulation/internal/mdp"
	"github.com/caleberi/campus-simulation/internal/rl"
)

type TrainRequest struct {
	rl.Hyperparams
	Rewards mdp.RewardWeights `json:"rewards"`
	Rates   events.Rates      `json:"rates"`
}

type DayRequestBody struct {
	Epsilon    float64           `json:"epsilon"`
	AgentCount int               `json:"agentCount"`
	Seed       int64             `json:"seed"`
	Rewards    mdp.RewardWeights `json:"rewards"`
}
