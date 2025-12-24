package load

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"sync"
	"time"
)

// Runner manages the load test execution
type Runner struct {
	client  *http.Client
	results chan Result
}

// NewRunner creates a new load test runner
func NewRunner() *Runner {
	return &Runner{
		client: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        1000,
				MaxIdleConnsPerHost: 1000,
				IdleConnTimeout:     30 * time.Second,
			},
		},
		results: make(chan Result, 10000), // Buffered channel to prevent blocking
	}
}

// Run executes the load test based on the verified task
func (r *Runner) Run(ctx context.Context, task Task) <-chan Result {
	var wg sync.WaitGroup
	
	// Start workers
	for i := 0; i < task.Concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r.worker(ctx, task)
		}()
	}

	// Close results channel when all workers are done
	go func() {
		wg.Wait()
		close(r.results)
	}()

	return r.results
}

func (r *Runner) worker(ctx context.Context, task Task) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
			// Perform the request
			res := r.doRequest(task)
			
			// Send result (non-blocking if possible, but for stats we want all of them)
			select {
			case r.results <- res:
			case <-ctx.Done():
				return
			}
		}
	}
}

func (r *Runner) doRequest(task Task) Result {
	start := time.Now()
	var err error
	var statusCode int
	var bytesRead int64

	req, err := http.NewRequest(task.Method, task.URL, bytes.NewBuffer(task.Body))
	if err != nil {
		return Result{
			Timestamp: start,
			Error:     err,
		}
	}

	// Make sure we close the body so connection can be reused
	resp, err := r.client.Do(req)
	duration := time.Since(start)

	if err == nil {
		statusCode = resp.StatusCode
		// Read body to count bytes and allow connection reuse
		if resp.Body != nil {
			// discard body but count bytes
			written, _ := io.Copy(io.Discard, resp.Body)
			bytesRead = written
			resp.Body.Close()
		}
	}

	return Result{
		Timestamp:  start,
		Duration:   duration,
		StatusCode: statusCode,
		Error:      err,
		Bytes:      bytesRead,
	}
}
