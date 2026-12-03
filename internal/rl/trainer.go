package rl

import (
	"math/rand"
	"runtime"
	"sync"

	"github.com/caleberi/campus-simulation/internal/events"
	"github.com/caleberi/campus-simulation/internal/graph"
	"github.com/caleberi/campus-simulation/internal/mdp"
	"github.com/caleberi/campus-simulation/internal/timetable"
)

type Hyperparams struct {
	Episodes     int     `json:"episodes"`
	Alpha        float64 `json:"alpha"`
	Gamma        float64 `json:"gamma"`
	Epsilon      float64 `json:"epsilon"`
	EpsilonDecay float64 `json:"epsilonDecay"`
	MinEpsilon   float64 `json:"minEpsilon"`
	AgentCount   int     `json:"agentCount"`
	Seed         int64   `json:"seed"`
}

func DefaultHyperparams() Hyperparams {
	return Hyperparams{
		Episodes:     40,
		Alpha:        0.25,
		Gamma:        0.95,
		Epsilon:      0.35,
		EpsilonDecay: 0.97,
		MinEpsilon:   0.05,
		AgentCount:   15,
		Seed:         42,
	}
}

func (h Hyperparams) WithDefaults() Hyperparams {
	d := DefaultHyperparams()
	if h.Episodes <= 0 {
		h.Episodes = d.Episodes
	}
	if h.Alpha <= 0 {
		h.Alpha = d.Alpha
	}
	if h.Gamma <= 0 {
		h.Gamma = d.Gamma
	}
	if h.Epsilon <= 0 {
		h.Epsilon = d.Epsilon
	}
	if h.EpsilonDecay <= 0 {
		h.EpsilonDecay = d.EpsilonDecay
	}
	if h.MinEpsilon <= 0 {
		h.MinEpsilon = d.MinEpsilon
	}
	if h.AgentCount <= 0 {
		h.AgentCount = d.AgentCount
	}
	return h
}

type AgentResult struct {
	AgentID  int
	Return   float64
	Attended int
	Late     int
	Missed   int
}

type EpisodeMetrics struct {
	Episode        int     `json:"episode"`
	MeanReturn     float64 `json:"meanReturn"`
	AttendanceRate float64 `json:"attendanceRate"`
	Epsilon        float64 `json:"epsilon"`
}

type TrainResult struct {
	Episodes []EpisodeMetrics `json:"episodes"`
	Summary  struct {
		FinalEpsilon   float64 `json:"finalEpsilon"`
		MeanReturnLast float64 `json:"meanReturnLast"`
		AttendLast     float64 `json:"attendanceRateLast"`
		Agents         int     `json:"agents"`
		Workers        int     `json:"workers"`
	} `json:"summary"`
}

type Trainer struct {
	Graph    *graph.Graph
	Courses  []timetable.Course
	Rewards  mdp.RewardWeights
	Rates    events.Rates
	Tables   []*QTable
	Schedules [][]timetable.Course
	mu       sync.RWMutex
}

func NewTrainer(g *graph.Graph, courses []timetable.Course, rw mdp.RewardWeights, rates events.Rates, agentCount int, seed int64) *Trainer {
	tables := make([]*QTable, agentCount)
	for i := range tables {
		tables[i] = NewQTable()
	}
	return &Trainer{
		Graph:     g,
		Courses:   courses,
		Rewards:   rw.WithDefaults(),
		Rates:     rates,
		Tables:    tables,
		Schedules: timetable.AssignSchedules(courses, agentCount, seed),
	}
}

func (t *Trainer) EnsureAgents(n int, seed int64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if len(t.Tables) == n {
		return
	}
	tables := make([]*QTable, n)
	for i := range tables {
		if i < len(t.Tables) {
			tables[i] = t.Tables[i]
		} else {
			tables[i] = NewQTable()
		}
	}
	t.Tables = tables
	t.Schedules = timetable.AssignSchedules(t.Courses, n, seed)
}

func (t *Trainer) Train(cfg Hyperparams) TrainResult {
	cfg = cfg.WithDefaults()
	t.EnsureAgents(cfg.AgentCount, cfg.Seed)

	eps := cfg.Epsilon
	workers := runtime.GOMAXPROCS(0)
	if workers > cfg.AgentCount {
		workers = cfg.AgentCount
	}

	out := TrainResult{}
	out.Summary.Agents = cfg.AgentCount
	out.Summary.Workers = workers

	env := mdp.NewEnv(t.Graph, t.Rewards)

	for ep := 0; ep < cfg.Episodes; ep++ {
		results := make([]AgentResult, cfg.AgentCount)
		WorkerPool(workers, cfg.AgentCount, func(id int) {
			results[id] = t.simulateAgentDay(id, env, cfg, eps, cfg.Seed+int64(ep*1000+id))
		})

		var sumRet float64
		var att, late, miss int
		for _, r := range results {
			sumRet += r.Return
			att += r.Attended
			late += r.Late
			miss += r.Missed
		}
		total := att + late + miss
		rate := 0.0
		if total > 0 {
			rate = float64(att+late) / float64(total)
		}
		out.Episodes = append(out.Episodes, EpisodeMetrics{
			Episode:        ep + 1,
			MeanReturn:     sumRet / float64(cfg.AgentCount),
			AttendanceRate: rate,
			Epsilon:        eps,
		})
		eps *= cfg.EpsilonDecay
		if eps < cfg.MinEpsilon {
			eps = cfg.MinEpsilon
		}
	}

	if len(out.Episodes) > 0 {
		last := out.Episodes[len(out.Episodes)-1]
		out.Summary.FinalEpsilon = last.Epsilon
		out.Summary.MeanReturnLast = last.MeanReturn
		out.Summary.AttendLast = last.AttendanceRate
	}
	return out
}

func (t *Trainer) simulateAgentDay(id int, env *mdp.Env, cfg Hyperparams, epsilon float64, seed int64) AgentResult {
	rng := rand.New(rand.NewSource(seed))
	sampler := &events.Sampler{Rates: t.Rates, RNG: rng}
	q := t.Tables[id]

	a := newAgent(id, env, t.Schedules[id], rng)
	if ev := sampler.MaybeWakeEvent(env.DormID); ev != nil {
		a.ActiveEvent = ev
		a.HoldUntil = mdp.DayStartMin + ev.Remaining
		a.Energy -= ev.EnergyHit
		a.Event = ev.Kind
	}

	var lastState string
	var lastAction mdp.Action
	haveLast := false

	for minute := mdp.DayStartMin; minute < mdp.DayEndMin; minute++ {
		// decay events
		if a.ActiveEvent != nil {
			a.ActiveEvent.Remaining--
			if a.ActiveEvent.Remaining <= 0 {
				a.ActiveEvent = nil
				a.Event = events.None
			} else {
				a.Event = a.ActiveEvent.Kind
			}
		} else if minute%25 == 0 && rng.Float64() < 0.4 {
			if ev := sampler.MaybeRandom(env.SocialID); ev != nil {
				a.ActiveEvent = ev
				a.Event = ev.Kind
				if ev.HoldNode != "" {
					a.HoldUntil = minute + ev.Remaining
				}
				a.Energy -= ev.EnergyHit
			}
		}

		env.TickMove(a, minute)

		// decision points roughly every 15 min or when pending class and idle
		st := env.Observe(a, minute)
		needDecision := minute%15 == 0 || (st.PendingClass && (a.Status == "idle" || a.Status == "resting" || a.Status == "social" || a.Status == ""))
		if a.HoldUntil > minute {
			needDecision = false
		}
		if needDecision {
			actions := mdp.MaskActions(st)
			key := st.Key()
			act := q.EpsilonGreedy(key, actions, epsilon, rng)
			step := env.ApplyAction(a, act, minute, rng)
			a.Return += step.Reward
			if haveLast {
				nextActions := mdp.MaskActions(env.Observe(a, minute))
				q.Update(lastState, lastAction, step.Reward, env.Observe(a, minute).Key(), nextActions, cfg.Alpha, cfg.Gamma)
			}
			lastState = key
			lastAction = act
			haveLast = true
		}

		a.Energy = clamp01(a.Energy - 0.0008)
		if a.Status == "in_class" {
			a.Energy = clamp01(a.Energy - 0.001)
		}
	}

	bonus := env.EndOfDayBonus(a)
	a.Return += bonus
	if haveLast {
		q.Update(lastState, lastAction, bonus, lastState, []mdp.Action{mdp.ActRest}, cfg.Alpha, cfg.Gamma)
	}

	return AgentResult{
		AgentID:  id,
		Return:   a.Return,
		Attended: a.Attended,
		Late:     a.Late,
		Missed:   a.Missed,
	}
}

func newAgent(id int, env *mdp.Env, schedule []timetable.Course, rng *rand.Rand) *mdp.AgentSnapshot {
	x, y, _ := env.BaseGraph.Position(env.DormID)
	return &mdp.AgentSnapshot{
		ID:         id,
		NodeID:     env.DormID,
		X:          x,
		Y:          y,
		Energy:     0.55 + rng.Float64()*0.35,
		Status:     "sleeping",
		Schedule:   schedule,
		Event:      events.None,
		LocalGraph: env.BaseGraph.Clone(),
	}
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func (t *Trainer) PolicySummaries() []PolicySummary {
	t.mu.RLock()
	defer t.mu.RUnlock()
	out := make([]PolicySummary, len(t.Tables))
	for i, q := range t.Tables {
		out[i] = q.Summarize(i)
	}
	return out
}

func (t *Trainer) QTables() []*QTable {
	return t.Tables
}

func (t *Trainer) AgentSchedules() [][]timetable.Course {
	return t.Schedules
}
