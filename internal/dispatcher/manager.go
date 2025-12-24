package dispatcher

import (
	"fmt"
	"goprobe/internal/core"
	"goprobe/internal/storage"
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

// DispatchTask purely selects a worker for now (Round Robin can be added here)
func (d *Dispatcher) Dispatch(task core.Task) error {
	workers := d.GetAvailableWorkers()
	if len(workers) == 0 {
		return fmt.Errorf("no workers available")
	}
	// TODO: Send task to worker via HTTP/RPC
	// For MVP, we just log it
	fmt.Printf("Dispatching task %s to %v workers\n", task.ID, len(workers))
	return nil
}
