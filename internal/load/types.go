package load

import (
	"net/http"
	"time"
)

// Task configuration for a load test
type Task struct {
	URL         string
	Method      string
	Body        []byte
	Concurrency int
	Duration    time.Duration
}

// Result of a single HTTP request
type Result struct {
	Timestamp  time.Time
	Duration   time.Duration
	StatusCode int
	Error      error
	Bytes      int64
}

// Stats holds aggregated metrics (simplified for now)
type Stats struct {
	Total      int64
	Success    int64
	Failure    int64
	TotalBytes int64
}
