package events

import "math/rand"

type Kind string

const (
	None         Kind = "none"
	Oversleep    Kind = "oversleep"
	Relationship Kind = "relationship"
	Accident     Kind = "accident"
	Traffic      Kind = "traffic"
	Sick         Kind = "sick"
	Chaos        Kind = "chaos"
)

type Event struct {
	Kind       Kind
	Remaining  int     // sim minutes left
	HoldNode   string  // optional forced location
	EdgeFactor float64 // traffic multiplier (>1 slows)
	EnergyHit  float64
}

type Rates struct {
	Oversleep    float64 `json:"oversleep"`
	Relationship float64 `json:"relationship"`
	Accident     float64 `json:"accident"`
	Traffic      float64 `json:"traffic"`
	Sick         float64 `json:"sick"`
	Chaos        float64 `json:"chaos"`
}

func DefaultRates() Rates {
	return Rates{
		Oversleep:    0.35,
		Relationship: 0.12,
		Accident:     0.05,
		Traffic:      0.18,
		Sick:         0.08,
		Chaos:        0.15,
	}
}

// Sampler draws per-agent local events (no shared mutable campus state).
type Sampler struct {
	Rates Rates
	RNG   *rand.Rand
}

func (s *Sampler) MaybeWakeEvent(dormID string) *Event {
	if s.RNG.Float64() < s.Rates.Oversleep {
		return &Event{
			Kind:      Oversleep,
			Remaining: 20 + s.RNG.Intn(40),
			HoldNode:  dormID,
			EnergyHit: 0.15,
		}
	}
	return nil
}

func (s *Sampler) MaybeRandom(socialID string) *Event {
	r := s.RNG.Float64()
	acc := 0.0
	try := func(p float64, e *Event) *Event {
		acc += p
		if r < acc {
			return e
		}
		return nil
	}
	if e := try(s.Rates.Relationship, &Event{
		Kind: Relationship, Remaining: 25 + s.RNG.Intn(35),
		HoldNode: socialID, EnergyHit: 0.1,
	}); e != nil {
		return e
	}
	if e := try(s.Rates.Accident, &Event{
		Kind: Accident, Remaining: 15 + s.RNG.Intn(30),
		EdgeFactor: 1.8, EnergyHit: 0.25,
	}); e != nil {
		return e
	}
	if e := try(s.Rates.Traffic, &Event{
		Kind: Traffic, Remaining: 20 + s.RNG.Intn(40),
		EdgeFactor: 1.5,
	}); e != nil {
		return e
	}
	if e := try(s.Rates.Sick, &Event{
		Kind: Sick, Remaining: 60 + s.RNG.Intn(60),
		EnergyHit: 0.35,
	}); e != nil {
		return e
	}
	if e := try(s.Rates.Chaos, &Event{
		Kind: Chaos, Remaining: 10 + s.RNG.Intn(20),
		EnergyHit: 0.05,
	}); e != nil {
		return e
	}
	return nil
}
