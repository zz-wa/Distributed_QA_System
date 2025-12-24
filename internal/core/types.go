package core

import "time"

// Task represents a load testing job submitted by a user
type Task struct {
	ID          string        `json:"id"`
	URL         string        `json:"url"`
	Method      string        `json:"method"`
	Concurrency int           `json:"concurrency"`
	Duration    string        `json:"duration"` // User friendly string (e.g. "10s")
	Status      string        `json:"status"`   // Pending, Running, Completed
}

// WorkerRegister represents a worker node registering with the master
type WorkerRegister struct {
	Address string `json:"address"` // IP:Port
}
