package api

import (
	"encoding/json"
	"fmt"
	"goprobe/internal/core"
	"goprobe/internal/dispatcher"
	"goprobe/internal/storage"
	"net/http"
	"time"
)

type Server struct {
	dispatcher *dispatcher.Dispatcher
	storage    *storage.Database
}

func NewServer(d *dispatcher.Dispatcher, db *storage.Database) *Server {
	return &Server{dispatcher: d, storage: db}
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

	// Persist to DB
	if err := s.storage.SaveTask(&task); err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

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

func (s *Server) HandleResult(w http.ResponseWriter, r *http.Request) {
	var result core.TaskResult
	if err := json.NewDecoder(r.Body).Decode(&result); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	
	fmt.Printf("Received Result for Task %s from %s: RPS=%.2f P99=%s\n", 
		result.TaskID, result.WorkerID, result.RPS, result.P99)

	if err := s.storage.SaveResult(&result); err != nil {
		fmt.Printf("Error saving result: %v\n", err)
	}
		
	w.WriteHeader(http.StatusOK)
}

func (s *Server) HandleListTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := s.storage.GetTasks()
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	var views []core.TaskSummaryView
	for _, t := range tasks {
		view := core.TaskSummaryView{
			ID:          t.ID,
			URL:         t.URL,
			Concurrency: t.Concurrency,
			Status:      t.Status,
		}
		
		// Try to find result
		if res, err := s.storage.GetResult(t.ID); err == nil {
			view.RPS = res.RPS
			view.P99 = res.P99
			if t.Status != "Completed" && res.RPS > 0 {
				view.Status = "Completed" // Auto-correct status if result exists
			}
		}
		
		views = append(views, view)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(views)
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
