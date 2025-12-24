package dispatcher

import (
	"fmt"
	"goprobe/internal/core"
	"sync"
)

type WorkerNode struct {
	Address  string
	LastSeen int64
}

type Dispatcher struct {
	workers map[string]*WorkerNode
	mu      sync.RWMutex
}

func New() *Dispatcher {
	return &Dispatcher{
		workers: make(map[string]*WorkerNode),
	}
}

func (d *Dispatcher) RegisterWorker(address string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.workers[address] = &WorkerNode{
		Address: address,
	}
	fmt.Printf("Worker registered: %s\n", address)
}

func (d *Dispatcher) GetAvailableWorkers() []string {
	d.mu.RLock()
	defer d.mu.RUnlock()
	
	nodes := make([]string, 0, len(d.workers))
	for addr := range d.workers {
		nodes = append(nodes, addr)
	}
	return nodes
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
