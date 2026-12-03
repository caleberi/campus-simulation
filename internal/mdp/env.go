package mdp

import (
	"math/rand"

	"github.com/caleberi/campus-simulation/internal/events"
	"github.com/caleberi/campus-simulation/internal/graph"
	"github.com/caleberi/campus-simulation/internal/timetable"
)

const (
	DayStartMin = 6 * 60
	DayEndMin   = 22 * 60
	WalkSpeed   = 1.0 // distance units per sim-minute (weights ≈ meters-ish)
)

type AgentSnapshot struct {
	ID          int
	NodeID      string
	X, Y        float64
	Energy      float64
	Action      Action
	Event       events.Kind
	Status      string
	PathNodeIDs []string
	Schedule    []timetable.Course
	Attended    int
	Late        int
	Missed      int
	Return      float64
	// Internal movement
	Path        []string
	PathIndex   int
	ArriveAt    int // sim minute when current leg/action completes
	TargetClass *timetable.Course
	HoldUntil   int
	DelayLeave  int
	LocalGraph  *graph.Graph // per-agent traffic multipliers
	ActiveEvent *events.Event
	DecidedFor  string // course id already decided
}

type StepResult struct {
	Reward   float64
	Done     bool
	Terminal bool
}

type Env struct {
	BaseGraph *graph.Graph
	Rewards   RewardWeights
	SocialID  string
	DormID    string
}

func NewEnv(g *graph.Graph, rw RewardWeights) *Env {
	dorm := "DORM"
	social := "SOC"
	if _, ok := g.Nodes[dorm]; !ok {
		for id, n := range g.Nodes {
			if n.LocationType == graph.LocDorm {
				dorm = id
				break
			}
		}
	}
	if _, ok := g.Nodes[social]; !ok {
		for id, n := range g.Nodes {
			if n.LocationType == graph.LocSocial {
				social = id
				break
			}
		}
	}
	return &Env{BaseGraph: g, Rewards: rw.WithDefaults(), DormID: dorm, SocialID: social}
}

func (e *Env) Observe(a *AgentSnapshot, minute int) State {
	next, mins, has := nextClass(a, minute)
	_ = next
	lt := graph.LocPath
	if n := e.BaseGraph.Nodes[a.NodeID]; n != nil {
		lt = n.LocationType
		if n.Type == graph.NodeIntersection {
			lt = graph.LocPath
		}
	}
	ev := events.None
	if a.ActiveEvent != nil {
		ev = a.ActiveEvent.Kind
	}
	return State{
		TimeBucket:       EncodeTimeBucket(minute),
		NextClassUrgency: EncodeUrgency(mins, has),
		LocationType:     lt,
		Energy:           EncodeEnergy(a.Energy),
		ActiveEvent:      ev,
		PendingClass:     has && a.DecidedFor != courseKey(next),
	}
}

func courseKey(c *timetable.Course) string {
	if c == nil {
		return ""
	}
	return c.ID
}

func nextClass(a *AgentSnapshot, minute int) (*timetable.Course, int, bool) {
	for i := range a.Schedule {
		c := &a.Schedule[i]
		if minute <= c.EndMin {
			// still upcoming or in progress window before end
			if minute < c.StartMin || (minute <= c.StartMin+5 && a.Status != "in_class" && a.Status != "missed") {
				return c, c.StartMin - minute, true
			}
			if minute >= c.StartMin && minute < c.EndMin && a.Status != "missed" && a.DecidedFor != c.ID {
				return c, 0, true
			}
		}
	}
	return nil, 0, false
}

func (e *Env) ApplyAction(a *AgentSnapshot, act Action, minute int, rng *rand.Rand) StepResult {
	a.Action = act
	r := 0.0
	if a.Energy < 0.35 {
		r -= e.Rewards.Fatigue
	}

	// Forced hold from event
	if a.ActiveEvent != nil && a.ActiveEvent.HoldNode != "" && a.HoldUntil > minute {
		a.Status = "held"
		return StepResult{Reward: r}
	}

	switch act {
	case ActRest:
		a.Status = "resting"
		a.Energy = clamp(a.Energy+0.08, 0, 1)
		// Only reward rest when tired — avoids dominating attendance learning.
		if a.Energy < 0.55 {
			r += e.Rewards.Sleep
		}
		if a.NodeID != e.DormID {
			e.startTravel(a, e.DormID, minute, 1.0)
			r -= e.Rewards.Travel * float64(max(0, a.ArriveAt-minute))
		}
	case ActSocialize:
		a.Status = "social"
		if a.ActiveEvent != nil && a.ActiveEvent.Kind == events.Relationship {
			r += e.Rewards.Social * 2
		} else {
			r += e.Rewards.Social * 0.35
		}
		e.startTravel(a, e.SocialID, minute, 1.0)
		r -= e.Rewards.Travel * float64(max(0, a.ArriveAt-minute))
	case ActSkipClass:
		c, _, has := nextClass(a, minute)
		if has {
			a.DecidedFor = c.ID
			a.Missed++
			a.Status = "skipped"
			r -= e.Rewards.Miss
		}
	case ActLeaveLate:
		c, _, has := nextClass(a, minute)
		if has {
			a.DecidedFor = c.ID
			a.TargetClass = c
			a.DelayLeave = minute + 5 + rng.Intn(8)
			a.Status = "delaying"
			r += e.Rewards.Late * 0.15 // weak shaping toward eventually going
		}
	case ActGoNow:
		c, _, has := nextClass(a, minute)
		if has {
			a.DecidedFor = c.ID
			a.TargetClass = c
			factor := 1.0
			if a.ActiveEvent != nil && a.ActiveEvent.EdgeFactor > 1 {
				factor = a.ActiveEvent.EdgeFactor
			}
			e.startTravel(a, c.BuildingID, minute, factor)
			r -= e.Rewards.Travel * a.travelCost()
			r += 1.5 // shaping: choosing to leave for class
			a.Status = "commuting"
		}
	}
	return StepResult{Reward: r}
}

func (a *AgentSnapshot) travelCost() float64 {
	if a.LocalGraph == nil || len(a.Path) < 2 {
		return 0
	}
	cost := 0.0
	for i := 0; i < len(a.Path)-1; i++ {
		cost += a.LocalGraph.Adj[a.Path[i]][a.Path[i+1]]
	}
	return cost
}

func (e *Env) startTravel(a *AgentSnapshot, dest string, minute int, edgeFactor float64) {
	// Fresh clone each trip so traffic factors do not compound.
	g := e.BaseGraph.Clone()
	a.LocalGraph = g
	if edgeFactor > 1 {
		for from, m := range g.Adj {
			for to := range m {
				if from < to {
					g.MultiplyEdge(from, to, edgeFactor)
				}
			}
		}
	}
	pr, ok := g.ShortestPath(a.NodeID, dest)
	if !ok || len(pr.NodeIDs) == 0 {
		a.Path = []string{a.NodeID}
		a.PathIndex = 0
		a.ArriveAt = minute
		a.PathNodeIDs = a.Path
		return
	}
	a.Path = pr.NodeIDs
	a.PathIndex = 0
	a.PathNodeIDs = append([]string(nil), pr.NodeIDs...)
	travelMin := int(pr.Cost / WalkSpeed)
	if travelMin < 1 && dest != a.NodeID {
		travelMin = 1
	}
	a.ArriveAt = minute + travelMin
}

func (e *Env) TickMove(a *AgentSnapshot, minute int) {
	// Classes that slipped by without arrival → miss
	if a.TargetClass != nil && minute > a.TargetClass.EndMin {
		a.Missed++
		a.Return -= e.Rewards.Miss
		a.Status = "missed"
		a.TargetClass = nil
		a.Path = nil
		a.PathNodeIDs = nil
		a.DelayLeave = 0
	}
	for i := range a.Schedule {
		c := &a.Schedule[i]
		if minute == c.EndMin+1 && a.DecidedFor != c.ID {
			a.DecidedFor = c.ID
			a.Missed++
			a.Return -= e.Rewards.Miss
		}
	}

	if a.DelayLeave > 0 && minute >= a.DelayLeave && a.TargetClass != nil && a.Status == "delaying" {
		factor := 1.0
		if a.ActiveEvent != nil && a.ActiveEvent.EdgeFactor > 1 {
			factor = a.ActiveEvent.EdgeFactor
		}
		e.startTravel(a, a.TargetClass.BuildingID, minute, factor)
		a.Status = "commuting"
		a.DelayLeave = 0
	}

	if len(a.Path) == 0 {
		return
	}
	if minute >= a.ArriveAt && a.PathIndex < len(a.Path)-1 {
		// jump to destination for timeline simplicity; interpolate in UI via path nodes
		a.PathIndex = len(a.Path) - 1
		a.NodeID = a.Path[a.PathIndex]
		if x, y, ok := e.BaseGraph.Position(a.NodeID); ok {
			a.X, a.Y = x, y
		}
	} else if len(a.Path) > 1 && minute < a.ArriveAt {
		// interpolate node index by time
		total := float64(a.ArriveAt - (a.ArriveAt - max(1, int(a.travelCost()/WalkSpeed))))
		_ = total
		start := a.ArriveAt - max(1, int(a.travelCost()/WalkSpeed))
		if a.ArriveAt > start {
			frac := float64(minute-start) / float64(a.ArriveAt-start)
			if frac < 0 {
				frac = 0
			}
			if frac > 1 {
				frac = 1
			}
			idx := int(frac * float64(len(a.Path)-1))
			a.PathIndex = idx
			a.NodeID = a.Path[idx]
			// lerp between current and next
			if idx < len(a.Path)-1 {
				n0 := e.BaseGraph.Nodes[a.Path[idx]]
				n1 := e.BaseGraph.Nodes[a.Path[idx+1]]
				local := frac*float64(len(a.Path)-1) - float64(idx)
				a.X = n0.X + (n1.X-n0.X)*local
				a.Y = n0.Y + (n1.Y-n0.Y)*local
			} else if x, y, ok := e.BaseGraph.Position(a.NodeID); ok {
				a.X, a.Y = x, y
			}
		}
	}

	// Arrival at class
	if a.TargetClass != nil && a.NodeID == a.TargetClass.BuildingID && minute >= a.ArriveAt {
		c := a.TargetClass
		if minute <= c.StartMin+5 {
			if minute <= c.StartMin {
				a.Attended++
				a.Status = "in_class"
				a.Return += e.Rewards.Attend
			} else {
				a.Late++
				a.Status = "in_class"
				a.Return += e.Rewards.Late
			}
		} else if minute < c.EndMin {
			a.Late++
			a.Status = "in_class"
			a.Return += e.Rewards.Late
		} else {
			a.Missed++
			a.Status = "missed"
			a.Return -= e.Rewards.Miss
		}
		a.TargetClass = nil
		a.Path = nil
		a.PathNodeIDs = nil
	}
}

func (e *Env) EndOfDayBonus(a *AgentSnapshot) float64 {
	total := a.Attended + a.Late + a.Missed
	if total == 0 {
		return 0
	}
	rate := float64(a.Attended+a.Late) / float64(total)
	if rate >= e.Rewards.AttendTarget {
		return e.Rewards.DayBonus * rate
	}
	return -e.Rewards.DayBonus * (e.Rewards.AttendTarget - rate)
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
