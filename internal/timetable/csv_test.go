package timetable

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseSampleCSV(t *testing.T) {
	path := filepath.Join("..", "..", "data", "sample-timetable.csv")
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	courses, err := ParseCSV(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(courses) < 5 {
		t.Fatalf("got %d courses", len(courses))
	}
	if !strings.Contains(courses[0].ID, "CS") && courses[0].BuildingID == "" {
		t.Fatal("unexpected first course")
	}
	sched := AssignSchedules(courses, 15, 1)
	if len(sched) != 15 || len(sched[0]) < 3 {
		t.Fatalf("schedules=%d first=%d", len(sched), len(sched[0]))
	}
}
