package mdp

import (
	"fmt"

	"github.com/caleberi/campus-simulation/internal/events"
	"github.com/caleberi/campus-simulation/internal/graph"
)

type Action string

const (
	ActGoNow      Action = "go_now"
	ActLeaveLate  Action = "leave_late"
	ActSkipClass  Action = "skip_class"
	ActSocialize  Action = "socialize"
	ActRest       Action = "rest"
)

var AllActions = []Action{ActGoNow, ActLeaveLate, ActSkipClass, ActSocialize, ActRest}

type EnergyLevel int

const (
	EnergyLow EnergyLevel = iota
	EnergyMid
	EnergyHigh
)

type State struct {
	TimeBucket       int
	NextClassUrgency int // 0=none, 1=far, 2=soon, 3=imminent
	LocationType     graph.LocationType
	Energy           EnergyLevel
	ActiveEvent      events.Kind
	PendingClass     bool
}

func (s State) Key() string {
	return fmt.Sprintf("%d|%d|%s|%d|%s|%t",
		s.TimeBucket, s.NextClassUrgency, s.LocationType, s.Energy, s.ActiveEvent, s.PendingClass)
}

func EncodeTimeBucket(minute int) int {
	// 6:00–22:00 → buckets of 1 hour starting at 6
	if minute < 6*60 {
		return 0
	}
	b := (minute - 6*60) / 60
	if b > 16 {
		b = 16
	}
	return b
}

func EncodeUrgency(minutesToClass int, hasClass bool) int {
	if !hasClass {
		return 0
	}
	if minutesToClass <= 10 {
		return 3
	}
	if minutesToClass <= 30 {
		return 2
	}
	return 1
}

func EncodeEnergy(e float64) EnergyLevel {
	if e < 0.35 {
		return EnergyLow
	}
	if e < 0.7 {
		return EnergyMid
	}
	return EnergyHigh
}

func MaskActions(s State) []Action {
	out := make([]Action, 0, len(AllActions))
	for _, a := range AllActions {
		switch a {
		case ActGoNow, ActLeaveLate, ActSkipClass:
			if !s.PendingClass {
				continue
			}
		}
		out = append(out, a)
	}
	if len(out) == 0 {
		return []Action{ActRest}
	}
	return out
}
