package api

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/caleberi/campus-simulation/internal/events"
	"github.com/caleberi/campus-simulation/internal/graph"
	"github.com/caleberi/campus-simulation/internal/mdp"
	"github.com/caleberi/campus-simulation/internal/rl"
	"github.com/caleberi/campus-simulation/internal/sim"
	"github.com/caleberi/campus-simulation/internal/timetable"
)

type Server struct {
	mu       sync.RWMutex
	Graph    *graph.Graph
	Courses  []timetable.Course
	Trainer  *rl.Trainer
	Rates    events.Rates
	Rewards  mdp.RewardWeights
	DataDir  string
}

func NewServer(dataDir string) (*Server, error) {
	s := &Server{
		DataDir: dataDir,
		Rates:   events.DefaultRates(),
		Rewards: mdp.DefaultRewardWeights(),
	}
	if err := s.loadDefaults(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Server) loadDefaults() error {
	mapPath := filepath.Join(s.DataDir, "sample-campus.geojson")
	b, err := os.ReadFile(mapPath)
	if err != nil {
		return err
	}
	g, err := graph.FromGeoJSON(b)
	if err != nil {
		return err
	}
	csvPath := filepath.Join(s.DataDir, "sample-timetable.csv")
	f, err := os.Open(csvPath)
	if err != nil {
		return err
	}
	defer f.Close()
	courses, err := timetable.ParseCSV(f)
	if err != nil {
		return err
	}
	s.Graph = g
	s.Courses = courses
	s.Trainer = rl.NewTrainer(g, courses, s.Rewards, s.Rates, 15, 42)
	return nil
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", s.handleHealth)
	mux.HandleFunc("/api/map", s.handleMap)
	mux.HandleFunc("/api/timetable", s.handleTimetable)
	mux.HandleFunc("/api/train", s.handleTrain)
	mux.HandleFunc("/api/policies", s.handlePolicies)
	mux.HandleFunc("/api/day", s.handleDay)
	return withCORS(mux)
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleMap(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.mu.RLock()
		dto := s.Graph.ToDTO()
		s.mu.RUnlock()
		writeJSON(w, http.StatusOK, dto)
	case http.MethodPost:
		body, err := io.ReadAll(r.Body)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		g, err := graph.FromGeoJSON(body)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		s.mu.Lock()
		s.Graph = g
		s.Trainer = rl.NewTrainer(g, s.Courses, s.Rewards, s.Rates, 15, 42)
		s.mu.Unlock()
		writeJSON(w, http.StatusOK, g.ToDTO())
	default:
		writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) handleTimetable(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	courses, err := timetable.ParseCSV(r.Body)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	s.mu.Lock()
	s.Courses = courses
	s.Trainer = rl.NewTrainer(s.Graph, courses, s.Rewards, s.Rates, 15, 42)
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"courses": len(courses)})
}

func (s *Server) handleTrain(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req TrainRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	s.mu.Lock()
	if req.Rewards != (mdp.RewardWeights{}) {
		s.Rewards = req.Rewards.WithDefaults()
	}
	if req.Rates != (events.Rates{}) {
		s.Rates = req.Rates
	}
	cfg := req.Hyperparams.WithDefaults()
	s.Trainer = rl.NewTrainer(s.Graph, s.Courses, s.Rewards, s.Rates, cfg.AgentCount, cfg.Seed)
	trainer := s.Trainer
	s.mu.Unlock()

	result := trainer.Train(cfg)
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handlePolicies(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	s.mu.RLock()
	summaries := s.Trainer.PolicySummaries()
	s.mu.RUnlock()
	writeJSON(w, http.StatusOK, map[string]any{"agents": summaries})
}

func (s *Server) handleDay(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req DayRequestBody
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	s.mu.RLock()
	g := s.Graph
	courses := s.Courses
	tables := s.Trainer.QTables()
	schedules := s.Trainer.AgentSchedules()
	rates := s.Rates
	rewards := s.Rewards
	s.mu.RUnlock()

	if req.Rewards != (mdp.RewardWeights{}) {
		rewards = req.Rewards.WithDefaults()
	}
	tl := sim.RolloutDay(g, courses, tables, schedules, rates, sim.DayRequest{
		Epsilon:    req.Epsilon,
		AgentCount: req.AgentCount,
		Seed:       req.Seed,
		Rewards:    rewards,
	})
	writeJSON(w, http.StatusOK, tl)
}

// ResolveDataDir finds the data directory relative to cwd or executable.
func ResolveDataDir() string {
	candidates := []string{"data", "../data", "../../data"}
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && st.IsDir() {
			abs, _ := filepath.Abs(c)
			return abs
		}
	}
	return "data"
}

func ContentTypeFromName(name string) string {
	if strings.HasSuffix(name, ".json") {
		return "application/json"
	}
	return "text/plain"
}
