package timetable

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

type Course struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	BuildingID string `json:"buildingId"`
	StartMin   int    `json:"startMin"` // minutes from midnight
	EndMin     int    `json:"endMin"`
	Days       string `json:"days"`
}

func ParseCSV(r io.Reader) ([]Course, error) {
	cr := csv.NewReader(r)
	cr.TrimLeadingSpace = true
	rows, err := cr.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rows) < 2 {
		return nil, fmt.Errorf("timetable: empty csv")
	}
	header := map[string]int{}
	for i, h := range rows[0] {
		header[strings.ToLower(strings.TrimSpace(h))] = i
	}
	need := []string{"course_id", "course_name", "building_id", "start_time", "end_time", "days"}
	for _, k := range need {
		if _, ok := header[k]; !ok {
			return nil, fmt.Errorf("timetable: missing column %s", k)
		}
	}
	out := make([]Course, 0, len(rows)-1)
	for _, row := range rows[1:] {
		if len(row) == 0 {
			continue
		}
		start, err := parseClock(row[header["start_time"]])
		if err != nil {
			return nil, err
		}
		end, err := parseClock(row[header["end_time"]])
		if err != nil {
			return nil, err
		}
		out = append(out, Course{
			ID:         strings.TrimSpace(row[header["course_id"]]),
			Name:       strings.TrimSpace(row[header["course_name"]]),
			BuildingID: strings.TrimSpace(row[header["building_id"]]),
			StartMin:   start,
			EndMin:     end,
			Days:       strings.TrimSpace(row[header["days"]]),
		})
	}
	return out, nil
}

func parseClock(s string) (int, error) {
	s = strings.TrimSpace(s)
	t, err := time.Parse("15:04", s)
	if err != nil {
		return 0, fmt.Errorf("bad time %q: %w", s, err)
	}
	return t.Hour()*60 + t.Minute(), nil
}

// AssignSchedules picks a random subset of courses per agent.
func AssignSchedules(courses []Course, agentCount int, seed int64) [][]Course {
	out := make([][]Course, agentCount)
	// Deterministic LCG for reproducibility without importing math/rand package coupling here.
	state := uint64(seed)
	next := func() int {
		state = state*6364136223846793005 + 1
		return int(state >> 33)
	}
	for i := 0; i < agentCount; i++ {
		n := 3 + next()%3 // 3–5 courses
		if n > len(courses) {
			n = len(courses)
		}
		perm := make([]Course, len(courses))
		copy(perm, courses)
		for j := len(perm) - 1; j > 0; j-- {
			k := next() % (j + 1)
			perm[j], perm[k] = perm[k], perm[j]
		}
		chosen := append([]Course(nil), perm[:n]...)
		// Sort by start time
		for a := 0; a < len(chosen); a++ {
			for b := a + 1; b < len(chosen); b++ {
				if chosen[b].StartMin < chosen[a].StartMin {
					chosen[a], chosen[b] = chosen[b], chosen[a]
				}
			}
		}
		out[i] = chosen
	}
	return out
}

func FormatMin(m int) string {
	h := m / 60
	mm := m % 60
	return fmt.Sprintf("%02d:%02d", h, mm)
}

func AtoiDefault(s string, d int) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		return d
	}
	return v
}
