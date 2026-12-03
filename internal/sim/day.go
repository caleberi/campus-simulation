package sim

import (
	"math/rand"
	"runtime"

	"github.com/caleberi/campus-simulation/internal/events"
	"github.com/caleberi/campus-simulation/internal/graph"
	"github.com/caleberi/campus-simulation/internal/mdp"
	"github.com/caleberi/campus-simulation/internal/rl"
	"github.com/caleberi/campus-simulation/internal/timetable"
)

type AgentMeta struct {
	ID       int                `json:"id"`
	Name     string             `json:"name"`
	Schedule []timetable.Course `json:"schedule"`
}

type TickAgent struct {
	ID          int         `json:"id"`
	X           float64     `json:"x"`
	Y           float64     `json:"y"`
	NodeID      string      `json:"nodeId"`
	Action      mdp.Action  `json:"action"`
	Event       events.Kind `json:"event"`
	Status      string      `json:"status"`
	PathNodeIDs []string    `json:"pathNodeIds"`
	Energy      float64     `json:"energy"`
	Return      float64     `json:"return"`
	Attended    int         `json:"attended"`
	Late        int         `json:"late"`
	Missed      int         `json:"missed"`
}

type Tick struct {
	T      int         `json:"t"`
	Agents []TickAgent `json:"agents"`
}

type DayTimeline struct {
	DurationMinutes int         `json:"durationMinutes"`
	StartMin        int         `json:"startMin"`
	Agents          []AgentMeta `json:"agents"`
	Ticks           []Tick      `json:"ticks"`
	Summary         struct {
		Attended int     `json:"attended"`
		Late     int     `json:"late"`
		Missed   int     `json:"missed"`
		MeanReturn float64 `json:"meanReturn"`
	} `json:"summary"`
}

type DayRequest struct {
	Epsilon    float64           `json:"epsilon"`
	AgentCount int               `json:"agentCount"`
	Seed       int64             `json:"seed"`
	Rewards    mdp.RewardWeights `json:"rewards"`
}

// RolloutDay runs one parallel day and records a timeline every sim-minute.
func RolloutDay(g *graph.Graph, courses []timetable.Course, tables []*rl.QTable, schedules [][]timetable.Course, rates events.Rates, req DayRequest) DayTimeline {
	agentCount := len(tables)
	if req.AgentCount > 0 && req.AgentCount < agentCount {
		agentCount = req.AgentCount
	}
	if agentCount == 0 {
		agentCount = 15
		tables = make([]*rl.QTable, agentCount)
		for i := range tables {
			tables[i] = rl.NewQTable()
		}
		schedules = timetable.AssignSchedules(courses, agentCount, req.Seed)
	}
	if len(schedules) < agentCount {
		schedules = timetable.AssignSchedules(courses, agentCount, req.Seed)
	}

	rw := req.Rewards.WithDefaults()
	env := mdp.NewEnv(g, rw)
	epsilon := req.Epsilon
	seed := req.Seed
	if seed == 0 {
		seed = 7
	}

	type private struct {
		agent *mdp.AgentSnapshot
		rng   *rand.Rand
		samp  *events.Sampler
		q     *rl.QTable
	}

	priv := make([]*private, agentCount)
	workers := runtime.GOMAXPROCS(0)
	if workers > agentCount {
		workers = agentCount
	}

	rl.WorkerPool(workers, agentCount, func(id int) {
		rng := rand.New(rand.NewSource(seed + int64(id)*997))
		a := &mdp.AgentSnapshot{
			ID:         id,
			NodeID:     env.DormID,
			Energy:     0.55 + rng.Float64()*0.35,
			Status:     "sleeping",
			Schedule:   schedules[id],
			Event:      events.None,
			LocalGraph: g.Clone(),
		}
		if x, y, ok := g.Position(env.DormID); ok {
			a.X, a.Y = x, y
		}
		samp := &events.Sampler{Rates: rates, RNG: rng}
		if ev := samp.MaybeWakeEvent(env.DormID); ev != nil {
			a.ActiveEvent = ev
			a.HoldUntil = mdp.DayStartMin + ev.Remaining
			a.Energy -= ev.EnergyHit
			a.Event = ev.Kind
		}
		priv[id] = &private{agent: a, rng: rng, samp: samp, q: tables[id]}
	})

	meta := make([]AgentMeta, agentCount)
	for i := 0; i < agentCount; i++ {
		meta[i] = AgentMeta{
			ID:       i,
			Name:     studentName(i),
			Schedule: schedules[i],
		}
	}

	duration := mdp.DayEndMin - mdp.DayStartMin
	ticks := make([]Tick, 0, duration)

	for minute := mdp.DayStartMin; minute < mdp.DayEndMin; minute++ {
		rl.WorkerPool(workers, agentCount, func(id int) {
			p := priv[id]
			a := p.agent
			if a.ActiveEvent != nil {
				a.ActiveEvent.Remaining--
				if a.ActiveEvent.Remaining <= 0 {
					a.ActiveEvent = nil
					a.Event = events.None
				} else {
					a.Event = a.ActiveEvent.Kind
				}
			} else if minute%25 == 0 && p.rng.Float64() < 0.4 {
				if ev := p.samp.MaybeRandom(env.SocialID); ev != nil {
					a.ActiveEvent = ev
					a.Event = ev.Kind
					if ev.HoldNode != "" {
						a.HoldUntil = minute + ev.Remaining
					}
					a.Energy -= ev.EnergyHit
				}
			}

			env.TickMove(a, minute)

			st := env.Observe(a, minute)
			need := minute%15 == 0 || (st.PendingClass && (a.Status == "idle" || a.Status == "resting" || a.Status == "social" || a.Status == "sleeping" || a.Status == ""))
			if a.HoldUntil > minute {
				need = false
			}
			if need {
				actions := mdp.MaskActions(st)
				act := p.q.EpsilonGreedy(st.Key(), actions, epsilon, p.rng)
				step := env.ApplyAction(a, act, minute, p.rng)
				a.Return += step.Reward
			}
			if a.Status == "sleeping" && minute > mdp.DayStartMin+30 {
				a.Status = "idle"
			}
			a.Energy -= 0.0008
			if a.Energy < 0 {
				a.Energy = 0
			}
		})

		tickAgents := make([]TickAgent, agentCount)
		for id := 0; id < agentCount; id++ {
			a := priv[id].agent
			tickAgents[id] = TickAgent{
				ID:          id,
				X:           a.X,
				Y:           a.Y,
				NodeID:      a.NodeID,
				Action:      a.Action,
				Event:       a.Event,
				Status:      a.Status,
				PathNodeIDs: append([]string(nil), a.PathNodeIDs...),
				Energy:      a.Energy,
				Return:      a.Return,
				Attended:    a.Attended,
				Late:        a.Late,
				Missed:      a.Missed,
			}
		}
		ticks = append(ticks, Tick{T: minute, Agents: tickAgents})
	}

	// end-of-day bonus
	var sumRet float64
	var att, late, miss int
	for id := 0; id < agentCount; id++ {
		a := priv[id].agent
		a.Return += env.EndOfDayBonus(a)
		sumRet += a.Return
		att += a.Attended
		late += a.Late
		miss += a.Missed
	}

	tl := DayTimeline{
		DurationMinutes: duration,
		StartMin:        mdp.DayStartMin,
		Agents:          meta,
		Ticks:           ticks,
	}
	tl.Summary.Attended = att
	tl.Summary.Late = late
	tl.Summary.Missed = miss
	tl.Summary.MeanReturn = sumRet / float64(agentCount)
	return tl
}

func studentName(i int) string {
	names := []string{
		"Ava", "Ben", "Chen", "Dia", "Eli", "Faye", "Gus", "Hana",
		"Ivan", "Jade", "Kai", "Lina", "Mo", "Nora", "Omar",
	}
	if i >= 0 && i < len(names) {
		return names[i]
	}
	return "Student"
}
