package dispatcher

import (
	"bytes"
	"encoding/json"
	"fmt"
	"goprobe/internal/core"
	"goprobe/internal/storage"
	"net/http"
	"sync"
)

type WorkerNode struct {
	Address  string
	LastSeen int64
}

type Dispatcher struct {
	storage *storage.Database
	mu      sync.RWMutex
}

func New(db *storage.Database) *Dispatcher {
	return &Dispatcher{
		storage: db,
	}
}

func (d *Dispatcher) RegisterWorker(address string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.storage.RegisterWorker(address, 0)
	fmt.Printf("Worker registered: %s\n", address)
}

func (d *Dispatcher) GetAvailableWorkers() []string {
	d.mu.RLock()
	defer d.mu.RUnlock()
	
	nodes, err := d.storage.GetWorkers()
	if err != nil {
		fmt.Printf("Error getting workers: %v\n", err)
		return []string{}
	}

	result := make([]string, len(nodes))
	for i, n := range nodes {
		result[i] = n.Address
	}
	return result
}

// DispatchTask currently selects the first available worker (Simple Scheduler)
func (d *Dispatcher) Dispatch(task core.Task) error {
	workers := d.GetAvailableWorkers()
	if len(workers) == 0 {
		return fmt.Errorf("no workers available")
	}

	// Simple Strategy: Pick the first one (Round Robin can be added later)
	workerAddr := workers[0]
	fmt.Printf("Dispatching task %s to worker %s\n", task.ID, workerAddr)

	data, err := json.Marshal(task)
	if err != nil {
		return fmt.Errorf("failed to marshal task: %v", err)
	}

	resp, err := http.Post(workerAddr+"/task", "application/json", bytes.NewBuffer(data))
	if err != nil {
		return fmt.Errorf("failed to send task to worker %s: %v", workerAddr, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("worker %s returned status %d", workerAddr, resp.StatusCode)
	}

	// Update Task Status
	task.Status = "Running"
	if err := d.storage.SaveTask(&task); err != nil {
		fmt.Printf("Warning: Failed to update task status: %v\n", err)
	}

	return nil
}
