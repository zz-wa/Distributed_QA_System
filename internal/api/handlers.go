package api

import (
	"encoding/json"
	"fmt"
	"goprobe/internal/core"
	"goprobe/internal/dispatcher"
	"net/http"
	"time"
)

type Server struct {
	dispatcher *dispatcher.Dispatcher
}

func NewServer(d *dispatcher.Dispatcher) *Server {
	return &Server{dispatcher: d}
}

func (s *Server) HandleTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var task core.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	task.ID = fmt.Sprintf("task-%d", time.Now().Unix())
	task.Status = "Pending"

	if err := s.dispatcher.Dispatch(task); err != nil {
		http.Error(w, fmt.Sprintf("Failed to dispatch: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"id":     task.ID,
		"status": "Submitted",
	})
}

func (s *Server) HandleRegister(w http.ResponseWriter, r *http.Request) {
	var req core.WorkerRegister
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	s.dispatcher.RegisterWorker(req.Address)
	w.WriteHeader(http.StatusOK)
}
