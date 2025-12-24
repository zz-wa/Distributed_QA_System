package core

import "time"

// Task represents a load testing job submitted by a user
type Task struct {
	ID          string        `json:"id" gorm:"primaryKey"`
	URL         string        `json:"url"`
	Method      string        `json:"method"`
	Concurrency int           `json:"concurrency"`
	Duration    string        `json:"duration"` // User friendly string (e.g. "10s")
	Status      string        `json:"status"`   // Pending, Running, Completed
}

// TaskResult represents the summary received from a worker
type TaskResult struct {
	TaskID   string  `json:"task_id" gorm:"index"`
	WorkerID string  `json:"worker_id"`
	RPS      float64 `json:"rps"`
	P99      string  `json:"p99"` // Duration string
	Success  int64   `json:"success"`
	Failures int64   `json:"failures"`
}

// WorkerRegister represents a worker node registering with the master
type WorkerRegister struct {
	Address string `json:"address"` // IP:Port
}
