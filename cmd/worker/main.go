package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"goprobe/internal/core"
	"goprobe/internal/load"
	"goprobe/internal/stats"
	"log"
	"net/http"
	"time"
)

var (
	masterURL string
	port      int
)

func main() {
	flag.StringVar(&masterURL, "master", "http://localhost:8080", "Master Node URL")
	flag.IntVar(&port, "p", 9090, "Worker Port")
	flag.Parse()

	// 1. Register with Master
	go registerWorker()

	// 2. Start Worker Server
	http.HandleFunc("/task", handleTask)
	
	addr := fmt.Sprintf(":%d", port)
	fmt.Printf("Worker Node listening on %s...\n", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Worker failed: %v", err)
	}
}

func registerWorker() {
	// Retry loop for registration
	for {
		req := core.WorkerRegister{
			Address: fmt.Sprintf("http://localhost:%d", port),
		}
		data, _ := json.Marshal(req)
		
		req, _ := http.NewRequest("POST", masterURL+"/api/v1/register", bytes.NewBuffer(data))
		req.Header.Set("Authorization", "Bearer secret-goprobe-token")
		req.Header.Set("Content-Type", "application/json")

		resp, err := http.DefaultClient.Do(req)
		if err == nil && resp.StatusCode == 200 {
			fmt.Println("Successfully registered with Master")
			resp.Body.Close()
			return
		}
		
		fmt.Printf("Failed to register: %v. Retrying in 3s...\n", err)
		time.Sleep(3 * time.Second)
	}
}

func handleTask(w http.ResponseWriter, r *http.Request) {
	var task core.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		http.Error(w, "Invalid Task", http.StatusBadRequest)
		return
	}

	fmt.Printf("Received Task: %s target %s\n", task.ID, task.URL)
	go executeTask(task)
	
	w.WriteHeader(http.StatusOK)
}

func executeTask(t core.Task) {
	duration, _ := time.ParseDuration(t.Duration)
	if duration == 0 {
		duration = 10 * time.Second
	}

	loadTask := load.Task{
		URL:         t.URL,
		Method:      t.Method,
		Concurrency: t.Concurrency,
		Duration:    duration,
	}

	runner := load.NewRunner()
	ctx := context.Background() // TODO: Handle cancellation
	results := runner.Run(ctx, loadTask)

	// Collect local stats
	collector := stats.NewCollector()
	for res := range results {
		collector.Add(res)
	}
	
	summary := collector.Calculate(duration)
	// For now, just print summary to Worker stdout
	fmt.Printf("Task %s Completed. RPS: %.2f, P99: %v\n", t.ID, summary.RPS, summary.P99)

	// Send result back to Master
	result := core.TaskResult{
		TaskID:   t.ID,
		WorkerID: fmt.Sprintf("http://localhost:%d", port),
		RPS:      summary.RPS,
		P99:      summary.P99.String(),
		Success:  summary.Success,
		Failures: summary.Failures,
	}
	
	data, _ := json.Marshal(result)
	req, _ := http.NewRequest("POST", masterURL+"/api/v1/result", bytes.NewBuffer(data))
	req.Header.Set("Authorization", "Bearer secret-goprobe-token")
	req.Header.Set("Content-Type", "application/json")
	http.DefaultClient.Do(req)
}
