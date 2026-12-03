package mdp

type RewardWeights struct {
	Attend      float64 `json:"attend"`
	Late        float64 `json:"late"`
	Miss        float64 `json:"miss"`
	Sleep       float64 `json:"sleep"`
	Social      float64 `json:"social"`
	Fatigue     float64 `json:"fatigue"`
	Travel      float64 `json:"travel"`
	DayBonus    float64 `json:"dayBonus"`
	AttendTarget float64 `json:"attendTarget"`
}

func DefaultRewardWeights() RewardWeights {
	return RewardWeights{
		Attend:       25,
		Late:         10,
		Miss:         20,
		Sleep:        2,
		Social:       1.5,
		Fatigue:      3,
		Travel:       0.01,
		DayBonus:     30,
		AttendTarget: 0.7,
	}
}

func (w RewardWeights) WithDefaults() RewardWeights {
	d := DefaultRewardWeights()
	if w.Attend == 0 {
		w.Attend = d.Attend
	}
	if w.Late == 0 {
		w.Late = d.Late
	}
	if w.Miss == 0 {
		w.Miss = d.Miss
	}
	if w.Sleep == 0 {
		w.Sleep = d.Sleep
	}
	if w.Social == 0 {
		w.Social = d.Social
	}
	if w.Fatigue == 0 {
		w.Fatigue = d.Fatigue
	}
	if w.Travel == 0 {
		w.Travel = d.Travel
	}
	if w.DayBonus == 0 {
		w.DayBonus = d.DayBonus
	}
	if w.AttendTarget == 0 {
		w.AttendTarget = d.AttendTarget
	}
	return w
}
