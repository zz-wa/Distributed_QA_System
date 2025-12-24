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
	"net"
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

	// 1. Try to find an available port starting from the requested one
	listener, err := findAvailablePort(port)
	if err != nil {
		log.Fatalf("Failed to find available port: %v", err)
	}
	
	// Update port to the one we actually bound to
	port = listener.Addr().(*net.TCPAddr).Port
	fmt.Printf("Worker Node listening on :%d...\n", port)

	// 2. Register with Master (NOW we know the correct port)
	go registerWorker()

	// 3. Start Worker Server
	http.HandleFunc("/task", handleTask)
	
	if err := http.Serve(listener, nil); err != nil {
		log.Fatalf("Worker failed: %v", err)
	}
}

func findAvailablePort(startPort int) (net.Listener, error) {
	for i := 0; i < 10; i++ { // Try up to 10 ports
		currentPort := startPort + i
		addr := fmt.Sprintf(":%d", currentPort)
		listener, err := net.Listen("tcp", addr)
		if err == nil {
			return listener, nil
		}
		fmt.Printf("Port %d in use, trying next...\n", currentPort)
	}
	return nil, fmt.Errorf("no available ports found after 10 attempts")
}

func registerWorker() {
	// Retry loop for registration
	for {
		req := core.WorkerRegister{
			Address: fmt.Sprintf("http://localhost:%d", port),
		}
		data, _ := json.Marshal(req)
		
		httpReq, _ := http.NewRequest("POST", masterURL+"/api/v1/register", bytes.NewBuffer(data))
		httpReq.Header.Set("Authorization", "Bearer secret-goprobe-token")
		httpReq.Header.Set("Content-Type", "application/json")

		resp, err := http.DefaultClient.Do(httpReq)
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
	ctx, cancel := context.WithTimeout(context.Background(), duration)
	defer cancel()
	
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
	httpReq, _ := http.NewRequest("POST", masterURL+"/api/v1/result", bytes.NewBuffer(data))
	httpReq.Header.Set("Authorization", "Bearer secret-goprobe-token")
	httpReq.Header.Set("Content-Type", "application/json")
	http.DefaultClient.Do(httpReq)
}
